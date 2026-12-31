package providerlisting

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
)

type listingMailer interface {
	SendProviderDelisted(ctx context.Context, orgID uuid.UUID, recipients []string, n email.ProviderNotice) error
	SendProviderRelisted(ctx context.Context, orgID uuid.UUID, recipients []string, n email.ProviderNotice) error
	SendWalletCeased(ctx context.Context, orgID uuid.UUID, recipients []string, n email.ProviderNotice) error
}

type orgDirectory interface {
	GetByID(ctx context.Context, id uuid.UUID) (organization.Organization, error)
	ListAdminEmails(ctx context.Context, orgID uuid.UUID) ([]string, error)
}

// MailNotifier mails an org's admins, through Yivi's own SMTP server or, without
// one, the org's own SMTP settings. An org with neither sees only that its wallet
// is suspended.
type MailNotifier struct {
	mail       listingMailer
	orgs       orgDirectory
	alert      Alerter
	appBaseURL string
	policyURL  string
}

// NewMailNotifier builds the notifier. policyURL may be empty until the
// revocation policy is published. alert hears about admins a notice missed.
func NewMailNotifier(mail listingMailer, orgs orgDirectory, alert Alerter, appBaseURL, policyURL string) *MailNotifier {
	return &MailNotifier{mail: mail, orgs: orgs, alert: alert, appBaseURL: strings.TrimRight(appBaseURL, "/"), policyURL: policyURL}
}

func (n *MailNotifier) ProviderDelisted(ctx context.Context, orgID uuid.UUID) error {
	return n.send(ctx, orgID, "suspended", n.mail.SendProviderDelisted)
}

func (n *MailNotifier) ProviderRelisted(ctx context.Context, orgID uuid.UUID) error {
	return n.send(ctx, orgID, "resumed", n.mail.SendProviderRelisted)
}

// WalletCeased tells an org's admins its wallet was revoked because its activity
// ended.
func (n *MailNotifier) WalletCeased(ctx context.Context, orgID uuid.UUID) error {
	return n.send(ctx, orgID, "revoked", n.mail.SendWalletCeased)
}

func (n *MailNotifier) send(ctx context.Context, orgID uuid.UUID, what string,
	send func(ctx context.Context, orgID uuid.UUID, recipients []string, n email.ProviderNotice) error,
) error {
	org, err := n.orgs.GetByID(ctx, orgID)
	if err != nil {
		return fmt.Errorf("providerlisting: org %s: %w", orgID, err)
	}
	admins, err := n.orgs.ListAdminEmails(ctx, orgID)
	if err != nil {
		return fmt.Errorf("providerlisting: admins of org %s: %w", orgID, err)
	}
	if len(admins) == 0 {
		return nil
	}
	err = send(ctx, orgID, admins, email.ProviderNotice{
		OrgName:   org.Name,
		WalletURL: n.appBaseURL + "/" + url.PathEscape(org.Slug),
		PolicyURL: n.policyURL,
	})
	// Sent once any admin has it: a retry would mail those again and again for as
	// long as one mailbox fails, so we are told about that mailbox instead.
	if partial, ok := errors.AsType[*email.PartialDeliveryError](err); ok {
		n.tellUsMissed(ctx, org, what, partial)
		return nil
	}
	if errors.Is(err, email.ErrNotConfigured) {
		slog.WarnContext(ctx, "providerlisting: neither we nor the org have SMTP settings; its admins are not mailed that the wallet was "+what,
			slog.String("org_id", orgID.String()))
		return nil
	}
	return err
}

func (n *MailNotifier) tellUsMissed(ctx context.Context, org organization.Organization, what string, partial *email.PartialDeliveryError) {
	text := fmt.Sprintf("The mail that the wallet of %s (%s) was %s did not reach %s. Its other admins got it.",
		org.Name, org.ID, what, strings.Join(partial.Failed, ", "))
	if err := n.alert.Alert(ctx, text); err != nil {
		slog.ErrorContext(ctx, "providerlisting: "+text, slog.Any("error", partial.Err), slog.Any("alert_error", err))
	}
}
