package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/identity"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/openid4vpverifier"
	presentationstore "github.com/privacybydesign/yivi-businesswallet/backend/internal/presentation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/session"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
)

// statusPending is the poll status for a not-yet-completed (or unknown/expired)
// presentation; it mirrors openid4vpverifier's pending status.
const statusPending = openid4vpverifier.StatusPending

type PendingInvite struct {
	ID               uuid.UUID
	OrganizationName string
	OrganizationSlug string
}

// invitationLookup lets login surface pending invitations for an email that has
// no account yet, so a brand-new invitee is routed to accept instead of a
// dead-end. Implemented by the organization store, injected to avoid a cycle.
type invitationLookup interface {
	PendingInvitationsForEmail(ctx context.Context, email user.Email) ([]PendingInvite, error)
}

// PendingInvitesError signals a successful email disclosure for someone with no
// account but open invitations: not an error to the caller, a routing signal.
type PendingInvitesError struct {
	Invites []PendingInvite
}

func (e *PendingInvitesError) Error() string {
	return "auth: no account for this email, but pending invitations exist"
}

// Session is a started OpenID4VP presentation returned to the client: an opaque
// id to poll plus the wallet deeplink to render as a QR / universal link.
type Session struct {
	ID         string `json:"id"`
	WalletLink string `json:"walletLink"`
}

type DisclosedIdentity struct {
	Email user.Email
	Name  identity.Name
	// DateOfBirth is the disclosed birth date ("2006-01-02"), part of the PID used
	// to match the person against KVK's register. Best-effort: empty when the
	// presentation carried no birth-date claim.
	DateOfBirth string
	// Phone is the disclosed mobile number (identity scope). Best-effort: empty
	// when the presentation carried no phone claim.
	Phone string
	// CredentialIssuedAt is the disclosed identity credential's issuer `iat`
	// (openid4vpverifier.Presentation.IdentityIssuedAt), zero when unknown. Used
	// by the re-identification credential-freshness check
	// (organization.Service.CompleteReverification).
	CredentialIssuedAt time.Time
}

// verifier is the slice of openid4vpverifier.Client the service needs, defined in
// the consumer so the service is testable without a live verifier. Its id
// argument is the verifier's transaction_id, never the client-facing session id.
type verifier interface {
	StartPresentation(ctx context.Context, scope openid4vpverifier.Scope, claims ...string) (openid4vpverifier.Session, error)
	Result(ctx context.Context, transactionID string) (openid4vpverifier.Presentation, error)
	Status(ctx context.Context, transactionID string) (string, error)
}

// presentations maps our opaque, client-facing session id to the verifier's
// transaction_id, so the externally-minted transaction_id never becomes the
// bearer the client presents to /claim. Defined in the consumer for testability.
type presentations interface {
	Create(ctx context.Context, transactionID string, maxTTL time.Duration) (id string, err error)
	TransactionID(ctx context.Context, id string) (string, error)
	Consume(ctx context.Context, id string) error
}

type Service struct {
	verifier      verifier
	presentations presentations
	users         *user.Store
	sessions      *session.Store
	invites       invitationLookup
	// bootstrap, on a DEV_MODE stack, makes the first unknown login its admin.
	bootstrap *DevBootstrap
}

// SetDevBootstrap turns on DEV_MODE's first-login admin.
func (s *Service) SetDevBootstrap(b *DevBootstrap) { s.bootstrap = b }

func NewService(
	verifier verifier,
	presentations presentations,
	users *user.Store,
	sessions *session.Store,
	invites invitationLookup,
) *Service {
	return &Service{
		verifier:      verifier,
		presentations: presentations,
		users:         users,
		sessions:      sessions,
		invites:       invites,
	}
}

func (s *Service) StartSession(ctx context.Context) (Session, error) {
	return s.startPresentation(ctx, openid4vpverifier.ScopeLogin)
}

// StartIdentitySession begins a disclosure for the invite-accept flow, which must
// match a real person, so it discloses a verified identity (passport/id-card) in
// addition to the email.
func (s *Service) StartIdentitySession(ctx context.Context) (Session, error) {
	return s.startPresentation(ctx, openid4vpverifier.ScopeIdentity)
}

// StartVogSession begins the opt-in pbdf.vog credential disclosure (#242 §4),
// requesting only the org's required function-aspect flags alongside the
// credential's core identity fields - never every aspectNN flag, never
// profileCodes as a blob.
func (s *Service) StartVogSession(ctx context.Context, requiredAspectCodes []string) (Session, error) {
	return s.startPresentation(ctx, openid4vpverifier.ScopeVog, vogAspectClaims(requiredAspectCodes)...)
}

// StartIdentityVogSession begins a combined disclosure: a verified identity (as
// StartIdentitySession) and the pbdf.vog credential in one presentation, for a
// member who has never identified and is asked for a VOG - one scan instead of
// being turned away to identify first.
func (s *Service) StartIdentityVogSession(ctx context.Context, requiredAspectCodes []string) (Session, error) {
	return s.startPresentation(ctx, openid4vpverifier.ScopeIdentityVog, vogAspectClaims(requiredAspectCodes)...)
}

func vogAspectClaims(codes []string) []string {
	claims := make([]string, len(codes))
	for i, c := range codes {
		claims[i] = openid4vpverifier.VogAspectClaim(c)
	}
	return claims
}

// loginTTL caps a login session: the page itself stops waiting after two
// minutes.
const loginTTL = 3 * time.Minute

func (s *Service) startPresentation(ctx context.Context, scope openid4vpverifier.Scope, claims ...string) (Session, error) {
	sess, err := s.verifier.StartPresentation(ctx, scope, claims...)
	if err != nil {
		return Session{}, fmt.Errorf("auth: start session: %w", err)
	}
	// The client polls / claims with this opaque id; the verifier's
	// transaction_id stays server-side, resolved via the presentation store.
	var maxTTL time.Duration
	if scope == openid4vpverifier.ScopeLogin {
		maxTTL = loginTTL
	}
	id, err := s.presentations.Create(ctx, sess.TransactionID, maxTTL)
	if err != nil {
		return Session{}, fmt.Errorf("auth: start session: %w", err)
	}
	return Session{ID: id, WalletLink: sess.WalletLink}, nil
}

func (s *Service) DiscloseIdentity(ctx context.Context, id string) (DisclosedIdentity, error) {
	res, err := s.result(ctx, id)
	if err != nil {
		return DisclosedIdentity{}, err
	}
	return extractIdentity(res)
}

// DiscloseVog reads a completed pbdf.vog disclosure (#242 §4). requiredAspectCodes
// must be the same list StartVogSession was called with, so the aspect claims
// read back are exactly the ones that were requested.
func (s *Service) DiscloseVog(ctx context.Context, id string, requiredAspectCodes []string) (DisclosedVog, error) {
	res, err := s.result(ctx, id)
	if err != nil {
		return DisclosedVog{}, err
	}
	return extractVog(res, requiredAspectCodes)
}

// DiscloseIdentityAndVog reads a completed combined disclosure
// (StartIdentityVogSession): the identity part and the pbdf.vog part, each
// read from its own credential so the two dateOfBirth claims stay apart.
func (s *Service) DiscloseIdentityAndVog(ctx context.Context, id string, requiredAspectCodes []string) (DisclosedIdentity, DisclosedVog, error) {
	res, err := s.result(ctx, id)
	if err != nil {
		return DisclosedIdentity{}, DisclosedVog{}, err
	}
	ident, err := extractIdentity(res)
	if err != nil {
		return DisclosedIdentity{}, DisclosedVog{}, err
	}
	disclosedVog, err := extractVog(res, requiredAspectCodes)
	if err != nil {
		return DisclosedIdentity{}, DisclosedVog{}, err
	}
	return ident, disclosedVog, nil
}

func (s *Service) Status(ctx context.Context, id string) (string, error) {
	transactionID, err := s.presentations.TransactionID(ctx, id)
	if err != nil {
		// An unknown/expired id is indistinguishable from a not-yet-finished
		// presentation here; report PENDING and let the frontend's timeout bound
		// the wait (mirrors the verifier's own pending/unknown conflation).
		if errors.Is(err, presentationstore.ErrNotFound) {
			return statusPending, nil
		}
		return "", err
	}
	return s.verifier.Status(ctx, transactionID)
}

func (s *Service) Authenticate(ctx context.Context, id string) (user.User, string, error) {
	res, err := s.result(ctx, id)
	if err != nil {
		return user.User{}, "", err
	}

	email, err := extractEmail(res)
	if err != nil {
		return user.User{}, "", err
	}

	u, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, user.ErrNotFound) {
		u, err = s.unknownUser(ctx, email)
	}
	if err != nil {
		return user.User{}, "", err
	}

	if err := s.presentations.Consume(ctx, id); err != nil {
		if errors.Is(err, presentationstore.ErrNotFound) {
			return user.User{}, "", errSessionNotFinished
		}
		return user.User{}, "", err
	}
	raw, err := s.sessions.Mint(ctx, u.ID, sha256.Sum256([]byte(id)))
	if err != nil {
		return user.User{}, "", err
	}
	return u, raw, nil
}

// result fetches the presentation, translating a not-yet-complete presentation
// (ErrPending) into errSessionNotFinished so the handler maps it to 409. An
// unknown/expired client id is likewise not-yet-finished from the caller's view.
func (s *Service) result(ctx context.Context, id string) (openid4vpverifier.Presentation, error) {
	transactionID, err := s.presentations.TransactionID(ctx, id)
	if err != nil {
		if errors.Is(err, presentationstore.ErrNotFound) {
			return openid4vpverifier.Presentation{}, errSessionNotFinished
		}
		return openid4vpverifier.Presentation{}, err
	}

	res, err := s.verifier.Result(ctx, transactionID)
	if errors.Is(err, openid4vpverifier.ErrPending) {
		return openid4vpverifier.Presentation{}, errSessionNotFinished
	}
	if err != nil {
		return openid4vpverifier.Presentation{}, err
	}
	return res, nil
}

// unknownUser answers a login by an address the wallet has no user for: its
// invitations, else on a DEV_MODE stack the bootstrap admin while unclaimed,
// else errUserNotInvited.
func (s *Service) unknownUser(ctx context.Context, email user.Email) (user.User, error) {
	err := s.invitedOrNotFound(ctx, email)
	if !errors.Is(err, errUserNotInvited) || s.bootstrap == nil {
		return user.User{}, err
	}
	u, claimed, cerr := s.bootstrap.claim(ctx, email)
	if cerr != nil {
		return user.User{}, cerr
	}
	if !claimed {
		return user.User{}, err
	}
	return u, nil
}

func (s *Service) invitedOrNotFound(ctx context.Context, email user.Email) error {
	if s.invites == nil {
		return errUserNotInvited
	}
	invites, err := s.invites.PendingInvitationsForEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("auth: lookup pending invitations: %w", err)
	}
	if len(invites) == 0 {
		return errUserNotInvited
	}
	return &PendingInvitesError{Invites: invites}
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	return s.sessions.Delete(ctx, rawToken)
}
