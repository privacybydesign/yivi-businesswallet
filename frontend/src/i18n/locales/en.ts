export const en = {
  common: {
    cancel: "Cancel",
    pages: "Pages",
    pageRange: "{{from}}–{{to}} of {{total}}",
    previousPage: "Previous",
    nextPage: "Next",
    canReview: "Can review",
    close: "Close",
    comingSoon: "Coming soon",
    copy: "Copy",
    copied: "Copied to clipboard.",
    copyFailed: "Could not copy to clipboard.",
    department: "Department",
    edit: "Edit",
    jobTitle: "Job title",
    colorScheme: "Appearance",
    colorSchemeName: {
      system: "Auto",
      light: "Light",
      dark: "Dark",
    },
    language: "Language",
    languageName: {
      en: "English",
      nl: "Nederlands",
    },
    loading: "Loading…",
    logOut: "Log out",
    name: "Name",
    orgLogoAlt: "Organization logo",
    phone: "Phone",
    role: "Role",
    save: "Save changes",
    saveError: "Could not save changes: {{message}}",
    saving: "Saving…",
    slug: "Slug",
    todayAt: "Today, {{time}}",
    yesterdayAt: "Yesterday, {{time}}",
  },
  nav: {
    dashboard: "Dashboard",
    members: "Members",
    identityProofing: "Identity proofing",
    identityProofingOverview: "Overview",
    flows: "Flows",
    reviews: "Reviews",
    reviewsWaiting: "waiting",
    messagesUnread: "unread",
    developers: "Developers",
    qerds: "Secure delivery",
    attestations: "Attestations",
    verifications: "Checks",
    postguard: "PostGuard files",
    signing: "Sign documents",
    credentialRequests: "Credential requests",
    auditLog: "Audit log",
    adminDashboard: "Overview",
    allOrganizations: "Organizations",
    identityReviews: "Identity reviews",
    admin: "Admin",
    platformAdmin: "Platform Admin",
    settings: "Settings",
    profile: "My profile",
    logIn: "Log in",
    openMenu: "Open menu",
    breadcrumb: "Breadcrumb",
  },
  orgSwitcher: {
    label: "Switch organization",
    select: "Select organization",
    allOrganizations: "All organizations",
    manageAll: "Manage all organizations",
    registerWallet: "Register a business wallet",
    invitations: "Pending invitations",
    empty: "No organizations yet",
  },
  enroll: {
    title: "Register a business wallet",
    subtitle: "Register your organization's wallet with its KVK number.",
    intro:
      "Enter your organization's KVK number and name. The wallet is created for that company and you become an owner.",
    kvkNumber: "KVK number",
    kvkPlaceholder: "e.g. 94861412",
    submit: "Register",
    consulting: "Registering…",
    registeredAt: "Wallet registered for {{org}}",
    yourRole: "The KVK lists you as: {{role}}",
    continue: "Go to {{org}}",
    notRepresentative:
      "The KVK does not list you as a representative of this company, so you can't register its wallet.",
    alreadyRegistered:
      "This company already has a business wallet. Ask an owner to invite you instead.",
    ebwoidMismatch:
      "The owner identification data (EBWOID) is for another company than this KVK number.",
    error: "Could not register the wallet: {{message}}",
    kind: {
      bestuurder: "Director (bestuurder)",
      gevolmachtigde: "Authorised representative (gevolmachtigde)",
      overig: "Representative",
    },
    authority: {
      sole: "acting alone",
      jointly: "acting jointly",
      beperkt: "beperkt (limited authority)",
      volledig: "volledig (full authority)",
    },
  },
  myInvitations: {
    title: "Invitations",
    subtitle: "Organizations that have invited you to join",
    empty: "You have no pending invitations.",
    loadError: "Could not load your invitations: {{message}}",
    accept: "Accept",
    decline: "Decline",
    back: "Back to invitations",
    underReview: "Under review",
    rejected: "Rejected",
  },
  profile: {
    title: "My profile",
    subtitle: "Your account and profile photo",
    photo: "Profile photo",
    photoIntro:
      "Your photo is shown wherever you appear in the app, such as member lists and the audit log. Only people in your organizations can see it.",
    photoAlt: "Your profile photo",
    photoChoose: "Choose photo",
    photoReplace: "Replace photo",
    photoRemove: "Remove photo",
    photoSave: "Save photo",
    photoHint:
      "PNG, JPEG, GIF or WebP, up to 8 MB. The photo is cropped square, scaled to 256 pixels and re-saved without camera data such as location.",
    photoTypeInvalid: "The photo must be a PNG, JPEG, GIF or WebP image.",
    photoTooLarge: "The photo is larger than 8 MB.",
    photoEmpty: "The photo file is empty.",
    photoSaveError: "Could not save the photo: {{message}}",
    photoRemoveError: "Could not remove the photo: {{message}}",
    account: "Account",
    email: "E-mail",
    accountHint:
      "Your name and e-mail come from the credentials you disclosed with your wallet, so they cannot be edited here.",
  },
  identityReviews: {
    title: "Identity reviews",
    subtitle:
      "Accept attempts where the disclosed legal name differs from the stored profile.",
    empty: "No identity reviews are pending.",
    loadError: "Could not load identity reviews: {{message}}",
    approve: "Approve",
    reject: "Reject",
    approved: "Identity approved",
    rejected: "Identity rejected",
    columns: {
      person: "Person",
      organization: "Organization",
      nameChange: "Stored → disclosed",
      requested: "Requested",
      actions: "Actions",
    },
  },
  disclosure: {
    openWallet: "Open your wallet",
    scanHint: "Scan the QR with your wallet, or open it on this device.",
    expired: "This QR code has expired.",
    refresh: "Show a new QR code",
  },
  claim: {
    issuedBy: "Issued by {{org}}",
    scanHint:
      "Scan the QR with your wallet, or open it on this device, to claim this credential.",
    openWallet: "Open wallet",
    txCode: "Transaction code: {{code}}",
    waiting: "Waiting for you to claim the credential…",
    claimedTitle: "Credential claimed",
    claimedHint: "This credential has been added to your wallet.",
    notFoundTitle: "Credential not found",
    notFoundHint: "This claim link is not valid or has expired.",
    unavailableTitle: "Credential not available",
    unavailableHint:
      "The organization withdrew this offer, so it can no longer be claimed. Contact them if you expected a credential.",
    errorTitle: "Something went wrong",
    errorHint: "This credential could not be loaded. Please try again.",
  },
  landing: {
    headline: "The digital wallet for your business.",
    subhead:
      "Yivi Business Wallet lets your organization prove who it is, issue credentials, and exchange legally-binding documents — all with privacy by design.",
    features: {
      passwordless: {
        title: "Passwordless sign-in",
        body: "Authenticate with your EU Digital Identity wallet — no passwords, no shared secrets.",
      },
      verified: {
        title: "KVK-verified organizations",
        body: "Every business wallet is confirmed against the Chamber of Commerce.",
      },
      delivery: {
        title: "Secure, legal delivery",
        body: "Send legally-binding registered messages and end-to-end encrypted files.",
      },
      attestations: {
        title: "Verifiable attestations",
        body: "Issue and manage credentials for your members and partners.",
      },
    },
  },
  login: {
    title: "Sign in",
    subtitle:
      "Use your EU Digital Identity wallet to sign in to the business wallet.",
    completing: "Completing sign-in…",
    notCompleted: "Login was not completed. Please try again.",
    credentialRejected: "This credential can't be used to sign in.",
    failed: "Sign-in could not be completed. Please try again.",
    notRegistered: "This email isn't registered yet.",
    notRegisteredHint:
      "Register a new business wallet, or ask your Business Wallet admin to invite you.",
    notRegisteredAction: "Register a business",
    sharesEmail: "Signing in shares only your email address.",
    registerLink: "Registering a new business? Register here",
  },
  // Inbound OpenID4VP: an external verifier asking the business wallet, as the
  // holder, to present an organization's credentials.
  verifications: {
    title: "Checks",
    subtitle:
      "Ask a business wallet to present a credential and check it against your own records.",
    loadError: "Could not load checks: {{message}}",
    start: {
      title: "Run a check",
      template: "Template",
      claims: "Claims",
      purpose: "Purpose",
      button: "Start check",
      noTemplates: "No check templates yet. Ask an administrator to add one.",
      noTemplatesAdmin:
        "No check templates yet. Add one with the button above.",
    },
    session: {
      scanHint:
        "Let the holder scan this QR with their phone, or send them the link. It opens their business wallet, where they choose what to share.",
      copyLink: "Copy link",
      copyWalletLink: "Copy wallet link",
      waiting: "Waiting for the holder…",
      newCheck: "New check",
      expiredHint:
        "This request expired before the holder answered. Start a new check.",
    },
    status: {
      pending: "Waiting",
      completed: "Answered",
      expired: "Expired",
    },
    result: {
      valid: "Valid",
      invalid: "Not valid",
      checks: "Checks",
      disclosed: "Shared data",
      passed: "Passed",
      failed: "Failed",
    },
    checks: {
      verified: "Signature and issuer verified",
      notExpired: "Not expired",
      issuedHere: "Issued by this organization",
      notRevoked: "Not revoked",
    },
    history: {
      title: "History",
      when: "When",
      template: "Template",
      status: "Status",
      result: "Result",
      actions: "Actions",
      view: "View",
      empty: "No checks yet.",
    },
    templates: {
      title: "Check templates",
      new: "New template",
      empty: "No check templates yet.",
      delete: "Delete template",
      confirmDelete:
        'Delete the template "{{name}}"? Checks already run from it keep their result.',
    },
    templateForm: {
      title: "New check template",
      name: "Name",
      nameRequired: "A name is required.",
      vct: "Credential type (vct)",
      vctRequired: "A credential type is required.",
      claims: "Claims to ask for",
      claimsRequired: "Enter at least one claim.",
      claimsHint:
        "Claim names as declared by the credential's schema, separated by commas.",
      schemaClaims: "This schema declares: {{claims}}",
      useSchemaClaims: "Use all",
      purpose: "Purpose shown to the holder",
      create: "Create template",
    },
  },
  openid4vp: {
    title: "Share organization credentials",
    starting: "Preparing the request…",
    requestedBy:
      "{{verifier}} is asking one of your organizations to share credentials.",
    pickOrg: "Choose the organization that will respond",
    noOrgs: "You are not a member of any organization that can respond.",
    selecting: "Sending the response…",
    minimisationHint:
      "Only the credentials the verifier asked for are shared, and only after approval.",
    completedTitle: "Response sent",
    completedHint:
      "{{verifier}} has received your organization's presentation.",
    completedDoneHint: "This request has been answered.",
    returnToVerifier: "Return to {{verifier}}",
    awaitingTitle: "Awaiting approval",
    awaitingHint:
      "The response will be sent once it has been approved within the organization.",
    deniedTitle: "Request declined",
    deniedHint: "This request was not fulfilled.",
    expiredTitle: "This request has expired",
    expiredHint: "Ask the verifier to start a new request.",
    invalidTitle: "This request can't be handled",
    startErrors: {
      invalidInvocation:
        "The link that brought you here is missing the parameters a verifier must supply.",
      invalidRequest:
        "The verifier's request is malformed or uses an unsupported form.",
      invalidRequestUriMethod:
        "The verifier asked for an unsupported way of fetching its request.",
      invalidRequestObject: "The verifier's request could not be validated.",
      requestUriUnreachable: "The verifier's request could not be fetched.",
      validationUnavailable:
        "This wallet cannot validate verifier requests yet.",
      failed: "Something went wrong. Please try again.",
    },
    errors: {
      otherSession: {
        title: "Request belongs to another session",
        hint: "This request was started by a different signed-in user.",
      },
      alreadyHandled: {
        title: "Request already handled",
        hint: "This request has already been answered or has expired.",
      },
      notFound: {
        title: "Request not found",
        hint: "This link is not valid or the request has expired.",
      },
      noMatchingCredential: {
        title: "No matching credential",
        hint: "This organization holds no credential that satisfies the verifier's request.",
      },
      presentationFailed: {
        title: "Response could not be sent",
        hint: "The presentation could not be delivered to the verifier. Ask the verifier to start a new request.",
      },
      failed: {
        title: "Something went wrong",
        hint: "The request could not be loaded. Please try again.",
      },
    },
  },
  register: {
    title: "Register a business wallet",
    subtitle: "New here? Register your company — no account needed yet.",
    intro:
      "Enter your organization's KVK number and name. You'll confirm your identity with your wallet, and we create the wallet and log you in as an owner.",
    kvkNumber: "KVK number",
    kvkPlaceholder: "e.g. 94861412",
    companyName: "Company name",
    companyNamePlaceholder: "e.g. Yivi B.V.",
    companyNameHint: "The name your company is registered under at the KVK.",
    companyNameRequired: "Enter your company's name, at most 200 characters.",
    unknownKvk:
      "This KVK number was not accepted. Check that it is the 8 digits of your company's KVK number.",
    startsInTestMode:
      "Your wallet starts in test mode. Yivi switches it to live once your company is confirmed.",
    slug: "Wallet handle (slug)",
    slugPlaceholder: "e.g. yivi",
    slugHint: "Used in the URL. Lowercase letters, numbers and hyphens.",
    slugTaken: "That handle is already taken. Please choose another.",
    slugInvalid:
      "Invalid handle. Use lowercase letters, numbers and hyphens only.",
    continue: "Continue",
    steps: {
      kvk: "Register your KVK",
      identity: "Prove your identity",
      onboard: "Onboard wallet",
    },
    identityTitle: "Prove your identity",
    identityIntro:
      "Confirm your identity with your EU Digital Identity wallet. Here's exactly what you'll share:",
    disclosure: {
      identityLabel: "Passport, ID card or residence permit",
      identityDetail:
        "Confirms your name, date of birth and nationality, so it is known who registered this company.",
      emailLabel: "Email address",
      emailDetail: "Becomes the address you sign in with.",
      phoneLabel: "Phone number",
      phoneDetail: "Added to your verified profile.",
    },
    disclosureFootnote:
      "Nothing is stored beyond what's needed to create your wallet and record who registered it.",
    onboardTitle: "Onboarding your wallet",
    registering: "Creating your wallet…",
    registeredAt: "Wallet registered for {{org}}",
    yourRole: "The KVK lists you as: {{role}}",
    enter: "Continue to {{org}}",
    notRepresentative:
      "The KVK does not list you as a representative of this company, so you can't register its wallet.",
    alreadyRegistered:
      "This company already has a business wallet. Ask an owner to invite you instead.",
    ebwoidMismatch:
      "The owner identification data (EBWOID) is for another company than this KVK number.",
    error: "Registration could not be completed. Please try again.",
    back: "Back",
    haveAccount: "Already have an account? Sign in",
  },
  inviteAccept: {
    title: "You're invited",
    invitedTo: "You've been invited to join {{org}}.",
    invitedAs: "Invited as {{name}}",
    forEmail: "For {{email}}",
    expires: "Expires {{date}}",
    accept: "Accept invitation",
    join: "Join {{org}}",
    invitedIntro: "You've been invited to join:",
    decline: "Decline",
    scanPrompt:
      "Scan with your wallet to confirm your identity and join {{org}}.",
    accepting: "Joining {{org}}…",
    declining: "Declining…",
    accepted: "Welcome to {{org}}",
    acceptedHint: "Your membership is active.",
    pendingReview: "Your identity needs review",
    pendingReviewHint:
      "An administrator will confirm your details before you join. You can close this page.",
    declined: "Invitation declined",
    declinedHint: "You can close this page.",
    goToApp: "Continue",
    retry: "Try again",
    loading: "Loading invitation…",
    errors: {
      notFound: {
        title: "Invitation not found",
        body: "This invitation link is not valid.",
      },
      expired: {
        title: "Invitation expired",
        body: "This invitation has expired. Ask the organization to send a new one.",
      },
      nameMismatch: {
        title: "Name doesn't match",
        body: "The name on your credential doesn't match the invitation. Ask the organization to re-send it with your correct name.",
      },
      emailMismatch: {
        title: "Different e-mail address",
        body: "This invitation was sent to a different e-mail address.",
      },
      alreadyMember: {
        title: "Already a member",
        body: "You're already a member of this organization.",
      },
      identityRejected: {
        title: "Identity not approved",
        body: "An administrator could not verify your identity for this invitation. Please contact the organization.",
      },
      disclosureFailed: {
        title: "Identity not confirmed",
        body: "Identity confirmation wasn't completed. Please try again.",
      },
      failed: {
        title: "Something went wrong",
        body: "Something went wrong. Please try again.",
      },
    },
  },
  reidentify: {
    loading: "Opening your re-identification…",
    title: "Confirm your identity again",
    intro:
      "{{org}} asks its members to prove their identity again from time to time. Scan the code with your wallet to confirm you are still you.",
    forEmail: "For {{email}}",
    start: "Confirm my identity",
    scanPrompt:
      "Scan this code with your wallet to confirm your identity for {{org}}.",
    done: "Your identity is confirmed",
    doneHint:
      "{{org}} has recorded the confirmation. You can close this page or go to the wallet.",
    goToApp: "Go to the wallet",
    retry: "Try again",
    errors: {
      linkTitle: "This link no longer works",
      linkBody:
        "Re-identification links expire, and a newer one replaces an older one. Ask an admin of the organization for a fresh link, or start it from the wallet.",
      emailTitle: "That wallet is not this member",
      emailBody:
        "The e-mail in the credential you presented is not the address this link was sent to. Use the wallet that holds that address.",
      nameTitle: "The name does not match",
      nameBody:
        "The name on the credential you presented differs from the name this organization has on file. Contact an admin of the organization so they can sort it out.",
      staleTitle: "This credential is too old",
      staleBody:
        "This organization only accepts a recently obtained identity credential. Get a fresh one from its issuer in your wallet, then open this link again.",
      genericTitle: "Could not confirm your identity",
      genericBody: "{{message}}",
    },
    banner: {
      requested: "{{org}} has asked you to confirm your identity again.",
      dueSoon: "Your identity confirmation for {{org}} expires on {{date}}.",
      overdue: "Your identity confirmation for {{org}} expired on {{date}}.",
      overdueNoDate: "Your identity confirmation for {{org}} has expired.",
      action: "Confirm my identity",
      error: "Could not start re-identification: {{message}}",
    },
  },
  identityProofing: {
    title: "Identity proofing",
    pause: {
      pausedTitle: "Identity proofing is paused",
      byPlatform:
        "The platform administrator paused identity proofing for this organisation. Contact them to resume it.",
      whatStops:
        "While paused, nothing new starts: no requests, no API calls and no hosted links. Sessions waiting for review are rejected, and their subjects told to try again later. Sessions already running still finish, and their webhooks still go out.",
      platformColumn: "Identity proofing",
      active: "Active",
      unknown: "Unknown",
      pausedByPlatform: "Paused by {{name}}",
      pausedByPlatformAdmin: "Paused by a platform admin",
      platformConfirmTitle: "Pause identity proofing for {{name}}?",
      byPlatformAdmin:
        "{{name}}, a platform administrator, paused identity proofing for this organisation. Contact them to resume it.",
      platformPause: "Pause",
      platformResume: "Resume",
    },
    overview: {
      apiDocs: "API docs",
      title: "Overview",
      subtitle: "What needs you, and who you are waiting for.",
      decision: {
        title: "Waiting for your decision",
        open: "Open Reviews",
        empty:
          "Nothing to review. When a check can't decide on its own, it shows up here.",
      },
      waiting: {
        title: "Waiting for the person",
        hint: "Sent, but not finished yet.",
        empty: "No check is waiting for a person.",
        forAdmin: "Waiting for an admin",
      },
      finished: {
        title: "Recently finished",
        empty:
          "No check has finished yet. Verified, failed and expired checks appear here.",
      },
      allPeople: "All people",
      summary_one:
        "Last 30 days: {{count}} check sent, {{verified}} verified, {{failed}} failed.",
      summary_other:
        "Last 30 days: {{count}} checks sent, {{verified}} verified, {{failed}} failed.",
      webhookAlertNoAnswer_one:
        "The webhook endpoint has not answered since {{since}}. {{count}} result is queued for retry.",
      webhookAlertNoAnswer_other:
        "The webhook endpoint has not answered since {{since}}. {{count}} results are queued for retry.",
      webhookAlert_one:
        "The webhook endpoint returns {{code}} since {{since}}. {{count}} result is queued for retry.",
      webhookAlert_other:
        "The webhook endpoint returns {{code}} since {{since}}. {{count}} results are queued for retry.",
      webhookAlertLink: "Open webhook",
    },
    requests: {
      empty: "No requests yet.",
      subject: "Person",
      noName: "No name given",
      atLeast: "{{count}}+",
      flow: "Flow",
      requestedBy: "Requested by",
      assurance: "Assurance",
      verifiedAs: "Verified as {{name}}",
    },
    methods: {
      idemApp: "Idem app",
      yiviApp: "Yivi app",
      browser: "Browser",
    },
    status: {
      pending: "Link sent",
      inProgress: "In progress",
      approved: "Verified",
      rejected: "Failed",
      needsReview: "Needs review",
      expired: "Expired",
      cancelled: "Cancelled",
    },
    rejectionReasons: {
      documentTypeNotAccepted: "document type not accepted by the flow",
      documentCountryNotAccepted: "issuing country not accepted by the flow",
      faceStepNotCompleted: "face verification not completed",
      faceNoMatch: "face did not match the document",
      ageNotDisclosed:
        "the Yivi app did not share whether the person is old enough",
      livenessFailed: "liveness check failed",
      docTampered: "document chip data was tampered with",
      chipCloneDetected: "cloned document chip detected",
      docExpired: "document expired",
      docNotAuthentic: "the document photographed is not genuine",
      docFieldsInvalid: "the document's printed data failed its check",
      docScanFailed:
        "the document photo did not succeed in any of its attempts",
      documentMismatch: "the document photographed is not the one read",
      assuranceNotMet: "below the flow's required assurance level",
      assuranceNotMetReached:
        "below the flow's required level: it needs eIDAS {{required}}, this check reached eIDAS {{reached}}",
      assuranceNotMetNone:
        "below the flow's required level: it needs eIDAS {{required}}, this check reached no eIDAS level",
      manualReviewRejected: "refused by a reviewer",
      reviewNotHolder: "a reviewer found that what was sent is someone else's",
      reviewAltered: "a reviewer found that what was sent looks altered",
      reviewLapsed: "not reviewed in time",
      legalRetention: "the organisation is bound by law to keep this data",
      orgPaused:
        "identity proofing was paused while the session waited for review; try again later",
      employmentNotProvided:
        "no Verzekeringsbericht was added in time after the identity check",
      identityMismatch:
        "a different person: the name or date of birth on the document is not the one the request was for",
      unknown: "the check did not pass ({{code}})",
      evidenceNotAsRequested:
        "a reviewer found that what was sent is not what was asked for",
    },
    errors: {
      noEncryptionKey:
        "This server has no encryption key for identity proofing. Ask your administrator to set IDENTITY_PROOFING_ENCRYPTION_KEY.",
      flowNotFound: "That flow no longer exists. Pick another one.",
      flowNotCompletable:
        "That flow captures the face in a browser, which the person cannot reach yet. Pick a flow that runs in the app.",
      flowNotAllowed:
        "That flow is no longer available to members. Pick another one.",
      memberNotFound: "That person is not a member of this organization.",
      noDefaultFlow:
        "Your organisation has no default flow. Pick a flow, or set a default on the Flows page.",
      proofingPaused: "Identity proofing is paused for this organisation.",
      apiKeyNotFound: "That API token no longer exists.",
      apiKeyNotRevealable:
        "This token was made before tokens could be shown again. Create a new one.",
      sessionNotFound: "That session no longer exists.",
      notUnderReview:
        "This session is no longer waiting for review: someone may have decided it already.",
      ownReview:
        "You sent this check, or it is about you, so another reviewer decides it.",
      addressNotUnderReview:
        "This address is no longer waiting for review: someone may have decided it already.",
      referencePhotoRequired:
        "This flow compares the face with your own photo of the person, which can only be sent through the API. Pick another flow.",
      organizationNotFound: "That organisation does not exist.",
      webhookNotFound:
        "The webhook endpoint no longer exists: someone may have removed it. Reload the page.",
      linkStarted:
        "This link was already opened somewhere else. Carry on there.",
      sessionOver: "This session has ended. Start a new one.",
      deviceActive:
        "The Idem app still has this session open: carry on there, or close it first.",
      appFinished: "The Idem app already did its part: carry on on this page.",
      hostedDisabled:
        "This flow's hosted page is switched off. Turn it on under Hosted page on the flow, or send the request another way.",
      redirectNotAllowed:
        "This page is not on one of your redirect origins. Add its origin under Settings › Data and privacy first.",
      redirectOriginInUse:
        "A flow's return page is on an origin you removed. Change the return page on that flow's Hosted page tab first.",
      dataRequestFlow:
        "See my data and Delete my data are the wallet's own flows: they cannot be changed.",
      diplomasNeedPage:
        "This flow asks for diplomas, which are uploaded on the page that runs the check. Show it on this screen or send a hosted link.",
      diplomasClosed:
        "Diplomas can only be added for a while after the identity check.",
      diplomasNotAsked: "This check does not ask for diplomas.",
      addressNeedsPage:
        "This flow asks for the address, which is entered on the page that runs the check. Show it on this screen or send a hosted link.",
      addressClosed:
        "The address can only be entered once, for a while after the identity check.",
      addressNotAsked: "This check does not ask for an address.",
      addressNotFound:
        "This address is not in the Dutch address register. Check the postal code, house number and street.",
      documentScanNeedsPage:
        "This flow photographs the document, which is done on the page that runs the check. Show it on this screen or send a hosted link.",
      documentScanFailed:
        "The photos of the document could not be used. Try again.",
      documentScanMismatch:
        "These photos belong to another check. Photograph the document again.",
      documentScanUnavailable:
        "The scan service could not hand over the result of this scan. Photograph the document again.",
      documentScanDone: "The document is already photographed.",
      documentScanPending:
        "Photograph the document first, then share your data from the Yivi app.",
      noDocumentScanner:
        "This server photographs no documents. Ask your administrator to set ID_SCAN_KEY_ID and ID_SCAN_SECRET.",
      employmentNeedsPage:
        "This flow asks for the UWV Verzekeringsbericht, which is uploaded on the page that runs the check. Show it on this screen or send a hosted link.",
      employmentClosed:
        "The Verzekeringsbericht can only be uploaded once, for a while after the identity check.",
      employmentNotAsked: "This check does not ask for a Verzekeringsbericht.",
      noEmploymentChecker:
        "This server checks no Verzekeringsbericht. Ask your administrator to set EMPLOYMENT_VALIDATOR_PROVIDER.",
      noDiplomaChecker:
        "This server checks no diplomas. Ask your administrator to set DIPLOMA_VALIDATOR_PROVIDER.",
      flowNoIdentity:
        "A data request flow must read the name and date of birth: the person's sessions are found by them.",
      dataFlowForMember:
        "A data request flow is for external people. Take it off the members' flows first.",
      exportUnavailable: "This data can no longer be downloaded.",
      reasonsMissing:
        "Every item this flow collects needs a reason in each language its hosted page offers. Fill them in on the Check tab first.",
      mandateWithdrawn:
        "Your mandate for this organization is no longer active, so its admin settings are closed to you. A legal representative can grant you a new one.",
      legalRetention:
        "A session the law makes you keep cannot be erased yet. Untick it.",
      tooLarge: "The file is too large.",
      sealCheckUnavailable:
        "The seal on the file cannot be checked right now. Try again in a few minutes.",
      sealUnchecked:
        "A document of this step has a seal that was never checked. Check the seal again before you accept it.",
      generic: "Something went wrong. Please try again.",
    },
    address: {
      overview: {
        label: "Address",
        detail: "Your postal address, which you enter yourself after the check",
        detailYivi:
          "Your registered address from the BRP, which the Yivi app shares",
      },
      identityDone: "Your identity is verified.",
      heading: "Now enter your address",
      intro:
        "Enter the address where you live. In the Netherlands, your postal code and house number fill in the street and city from the Dutch address register. It is kept with your verified identity.",
      lookup: {
        choose: "Which of these addresses is yours?",
        none: "This postal code and house number are not in the Dutch address register. Check them.",
        unavailable:
          "Your address cannot be looked up right now. Fill in the street and city yourself.",
      },
      netherlands: "Netherlands",
      fields: {
        street: "Street",
        houseNumber: "House number",
        postalCode: "Postal code",
        city: "City",
        country: "Country",
      },
      required: "Fill this in.",
      save: "Save address",
      closed: "The time to enter your address is up.",
      continue: "Continue",
    },
    diplomas: {
      overview: {
        label: "Diplomas",
        detail:
          "Your diploma extracts from DUO, which you upload after the check. We check DUO's signature and that they are in your name and date of birth.",
      },
      how: {
        login: "Log in to Mijn DUO with DigiD.",
        openDuo: "Open Mijn DUO",
        download:
          "Under “Mijn diploma's”, download the extract (uittreksel) of each diploma as a PDF.",
      },
      level: "level {{level}}",
      reasons: {
        notADiploma:
          "This is not a diploma extract from DUO. Download the original PDF from Mijn DUO.",
        signatureInvalid:
          "DUO's signature does not hold: the file was changed or not made by DUO. Download the original PDF again.",
        holderMismatch: "This diploma is not in your name and date of birth.",
        duplicate: "This diploma was added already.",
      },
    },
    employment: {
      overview: {
        label: "Verzekeringsbericht",
        detail:
          "Your Verzekeringsbericht from UWV, which you upload after the check. We check UWV's seal and that it is in your name and date of birth.",
      },
      how: {
        login: "Log in to Mijn UWV with DigiD.",
        openUwv: "Open Mijn UWV",
        download:
          "Under “Persoonlijke gegevens”, open “Arbeidsverleden” and download it as a PDF.",
      },
      kept: "Verzekeringsbericht of {{date}} accepted",
      keptChecks:
        "UWV's seal is valid, the file is unchanged, and it is in your name.",
      noRelations: "It lists no current employment.",
      period: "since {{from}}, last reported {{to}}",
      benefit: "(benefit)",
      otherIncome: "(other income)",
      review:
        "It lists no current job. The organisation reviews your Verzekeringsbericht. Your identity check stays verified.",
      reviewBenefit:
        "It lists a current benefit. The organisation reviews your Verzekeringsbericht. Your identity check stays verified.",
      reviewOtherIncome:
        "It lists other current income, paid without hours worked. The organisation reviews your Verzekeringsbericht. Your identity check stays verified.",
      reasons: {
        notAStatement:
          "This is not a UWV Verzekeringsbericht. Download it from Mijn UWV.",
        signatureInvalid:
          "UWV's seal does not hold: the file was changed or not made by UWV. Download it again and upload the original file.",
        holderMismatch: "This Verzekeringsbericht is in another person's name.",
        stale:
          "This Verzekeringsbericht is older than 30 days. Download a new one.",
        duplicate: "A Verzekeringsbericht was added already.",
      },
    },
    documents: {
      identityDone: "Your identity is verified.",
      heading: "Now add your documents",
      intro:
        "Upload the documents below as PDFs, all at once if you like. We check who issued each one and that it is in your name.",
      kinds: {
        diplomas: "Diploma extract from DUO",
        employment: "Verzekeringsbericht from UWV",
      },
      needed: "Still needed",
      added: "Added",
      choose: "Choose PDFs",
      chooseAnother: "Add another PDF",
      checking: "Checking…",
      unchanged:
        "Upload each PDF exactly as you downloaded it. A scan, a photo or a PDF printed again does not work.",
      closed: "The time to add documents is up.",
      continue: "Continue",
      needAll: "Add every document above to continue.",
      verdictsAnnounced: "Accepted: {{accepted}}. Refused: {{refused}}.",
      sealPending_one:
        "We received {{count}} document but could not check its seal right now. A reviewer checks it later. You do not need to do anything.",
      sealPending_other:
        "We received {{count}} documents but could not check their seals right now. A reviewer checks them later. You do not need to do anything.",
      reasons: {
        notSupported:
          "This is not a document we can check. Upload the original PDF, as you downloaded it.",
        notAsked: "This document is not asked for here.",
        tooMany: "You added the most diplomas a check takes.",
        checkFailed:
          "We could not check this file right now. Upload this file again.",
      },
    },
    flows: {
      eidas: "eIDAS {{level}}",
      noAssurance: "No minimum level",
    },
    send: {
      title: "Verify a person",
      brand: "Brand",
      brandOrg: "Your own branding",
      brandFlow: "The flow's brand: {{name}}",
      brandHint: "The name, logo and colours the person sees.",
      what: {
        legend: "What do you send?",
        identity: {
          title: "An identity check",
          hint: "The person proves who they are, with the steps of a flow you pick.",
        },
        data_access: {
          title: "See my data",
          hint: "The person asks what you hold about them. They prove who they are first, and see it once a reviewer approves.",
        },
        data_erasure: {
          title: "Delete my data",
          hint: "The person asks you to delete what you hold about them. They prove who they are first.",
        },
      },
      channel: "How does the person get the QR code?",
      channels: {
        email: {
          title: "Send by e-mail",
          hint: "A mail with the QR code and a link.",
        },
        onScreen: {
          title: "Show on this screen",
          hint: "For a person who is with you.",
        },
        link: {
          title: "Copy a link",
          hint: "You send the link yourself. It can be started once, within 72 hours.",
        },
      },
      linkReturn: {
        title: "Send back after the check",
        hint: "To {{url}}",
      },
      mailLifetime: "It works for {{minutes}} minutes after sending.",
      submitOnScreen: "Open page",
      submitLink: "Create link",
      linkTitle: "Link created",
      linkHint:
        "Send this link to the person, for example by chat. It can be started once, within 72 hours; the outcome appears on the People tab.",
      linkOpen: {
        label: "Open in new tab",
        newTab: "(opens a new tab)",
      },
      linkDone: "Done",
      email: "E-mail address",
      emailPlaceholder: "name@example.nl",
      emailRequired: "Enter a valid e-mail address.",
      diplomasOnScreen:
        "This flow asks for an address, diplomas or a Verzekeringsbericht, which are given on the page that runs the check, so it runs on this screen or as a link.",
      notLinkable:
        "This flow is not sent by e-mail or as a link, so the person does it on this screen.",
      addName: {
        title: "Add the person's name",
        hint: "Shown in your list until the check finishes; after that, the name from their document.",
        passNote: "Needed to match the name on their document.",
      },
      onlyThisPerson: {
        title: "Only let this person pass",
        hint: "The name and date of birth on their document must match, or the check is rejected.",
      },
      name: "Name",
      birthDate: "Date of birth",
      required: "(required)",
      nameRequired: "Enter the name of the person.",
      birthDateRequired: "Enter the date of birth.",
      flow: "Flow",
      submit: "Send request",
      cancel: "Cancel",
      noFlowsAdmin: "Create a flow first, on the Flows page.",
      noFlowsMember:
        "An admin has to make a flow available to members before you can send a request.",
      referencePhotoFlows:
        "Flows that match the face against your own photo of the person are not listed: your software sends those through the API, with the photo.",
    },
    onScreen: {
      title: "Verify a person",
      missingFlow:
        "This flow no longer exists or cannot be sent from here. Go back and pick another one.",
      identityInReview:
        "Your identity check is done. Someone will review it after you finish here.",
      steps: {
        overview: "What is collected",
        document: "Photograph your document",
        method: "Choose an app",
        session: "Scan the QR code",
        address: "Address",
        documents: "Documents",
      },
      overview: {
        heading: "{{name}} wants to verify your identity",
        headingEmbedded: "Confirm your identity",
        headingFollowUp: "One more step",
        introFollowUp: "Now with {{sources}}. {{name}} also receives:",
        intro: "You check your identity with {{sources}}. {{name}} receives:",
        noData: "Only the outcome: whether your identity was verified.",
        why: "Why:",
        retention_one:
          "This data is deleted at most {{count}} day after the check ends.",
        retention_other:
          "This data is deleted at most {{count}} days after the check ends.",
        support: "Questions? {{contact}}",
        privacy: "Privacy statement",
        cancel: "Cancel",
        continue: "Continue",
      },
      // The texts that follow from what the flow accepts (lib/consent.ts):
      // the BRP's personal data, which the Yivi app shares, documents, or
      // either.
      consent: {
        sources: {
          personal_data: "your personal data from the BRP",
          passport: "your passport",
          identity_card: "your identity card",
          residence_permit: "your residence permit",
          drivers_license: "your driving licence",
        },
        documents: {
          passport: "passport",
          identity_card: "identity card",
          residence_permit: "residence permit",
          drivers_license: "driving licence",
        },
        labels: {
          registeredData: "Name and personal data",
          bsn: "Citizen service number (BSN)",
        },
        dg1: {
          registered:
            "Your name and date of birth from the BRP, and whether you have Dutch nationality.",
          document:
            "Your name, date of birth and nationality, and the number and expiry date of your {{documents}}.",
          licence:
            "Your name and date of birth, and your driving licence's number and expiry date.",
          mixed:
            "Your name, date of birth and nationality. With your {{documents}}, also its number and expiry date.",
        },
        dg1WithoutBirthDate: {
          registered:
            "Your name from the BRP, and whether you have Dutch nationality.",
          document:
            "Your name and nationality, and the number and expiry date of your {{documents}}.",
          licence:
            "Your name, and your driving licence's number and expiry date.",
          mixed:
            "Your name and nationality. With your {{documents}}, also its number and expiry date.",
        },
        dg11: {
          registered: "Your citizen service number (BSN) from the BRP.",
          document:
            "Your personal number (BSN), if your {{documents}} stores it on its chip.",
          mixed:
            "Your BSN from the BRP. With your {{documents}}, your BSN if its chip stores it.",
          mixedBsnOnly:
            "Your BSN, if you share your personal data from the BRP.",
        },
        ageOver: {
          registered:
            "Only whether you are old enough, worked out from the BRP: not your date of birth.",
          document:
            "Only whether you are old enough, worked out from your {{documents}}: not your date of birth.",
          mixed:
            "Only whether you are old enough, worked out from the BRP or your {{documents}}: not your date of birth.",
        },
        photos: {
          sides: "Photos of the front and back of your {{documents}}.",
          sidesWithPassport:
            "Photos of the front and back of your {{documents}}. A passport's back is the page with your BSN.",
          sidesPassportFront:
            "Photos of the front and back of your {{documents}}. Of a passport, the front only.",
          passportFront: "A photo of the front of your passport.",
        },
      },
      attributeDetails: {
        dg2: "Your passport photo stored on the chip of your {{documents}}.",
        chip_checks: "Whether the chip is genuine and unaltered.",
        selfie: "A photo of your face taken during the check.",
        biometrics:
          "How well your face matches the photo on your {{documents}}.",
      },
      method: {
        heading: "How do you want to verify?",
        only: "You verify with the {{app}}: this check works with no other app. Make sure it is on your phone.",
        yivi: {
          title: "Yivi app",
          detail:
            "Share the passport, ID card or residence permit already in your Yivi app.",
          detailPersonalData:
            "Share a document or your personal data (loaded with DigiD) that this check accepts, from your Yivi app.",
        },
        idem: {
          title: "Idem app",
          detail:
            "Scan your passport or ID card with the Idem app and hold it to your phone to read its chip.",
        },
        back: "Back",
      },
      documentScan: {
        heading: "Photograph your ID",
        headings: {
          passport: "Photograph your passport",
          identity_card: "Photograph your ID card",
          residence_permit: "Photograph your residence permit",
          drivers_license: "Photograph your driving licence",
        },
        hint: "Take a photo of {{documents}} in the secure scan below.",
        sides: {
          passport: "the front and back of your passport",
          identity_card: "the front and back of your ID card",
          residence_permit: "the front and back of your residence permit",
          drivers_license: "the front and back of your driving licence",
        },
        passportHint: "A passport's back is the page with your BSN.",
        passportFront: "the front of your passport",
        frameTitle: "ID scan",
        start: "Photograph the document",
        finishing: "Adding the photos…",
        loading: "Loading the secure scan…",
        cancelled: "The photos were not taken. Try again.",
        retry: "Try again",
      },
      scan: {
        yiviHeading: "Scan with the Yivi app",
        yiviHint:
          "Open the Yivi app and scan this code, or tap the button if this page is on your phone.",
        openYivi: "Open in the Yivi app",
        getYivi: "No Yivi app yet? Get it from the",
        appStore: "App Store",
        playStore: "Google Play",
        yiviPrivacy: "Yivi's privacy policy",
        yiviPrivacyUrl: "https://www.yivi.app/en/privacy",
        idemHeading: "Scan with the Idem app",
        idemHint: "Open the Idem app and scan this code from inside the app.",
        openIdem: "Open in the Idem app",
        starting: "Starting the session…",
        expiresIn: "Valid for {{time}}",
        expired: "This code has expired.",
        restart: "Start again",
        startedElsewhere:
          "This check was started in another window: carry on in the app there.",
        inProgress: "The session is open on the phone.",
        newCode: "Show a new code",
        connectedHeading: "Continuing in the Idem app",
        connectedHint:
          "The phone has the session open. If the app is closed, a code to carry on appears here.",
        finishedHeading: "The Idem app is done",
        finishedHint:
          "The phone did its part. The check finishes on this page.",
        awayHeading: "The Idem app was closed",
        awayHint:
          "Scan this code with the Idem app to carry on where the session was, on the same phone or another one.",
        newCodeLoading: "Getting a new code…",
        newCodeHint:
          "App closed or another phone? A new code carries on where the session was.",
      },
      yiviEnded: "The Yivi app session ended: {{reason}}",
      yiviShared: "Shared from the Yivi app. Finishing the verification…",
      yiviCodes: {
        documentNotAccepted: "this flow does not accept the shared document.",
        ageNotDisclosed:
          "the shared document did not say whether you are old enough.",
        faceNotVerified: "the face check in the ID scan did not pass.",
      },
      ended: {
        title: "This check has ended",
        message: "It was not finished in time, so nothing was shared.",
      },
      outcome: {
        steps: {
          kinds: {
            address: "Address",
            diplomas: "Diploma",
            employment: "Verzekeringsbericht",
          },
          state: {
            received: "Received",
            checking: "Being checked",
            rejected: "Not accepted",
            missing: "Not received",
            open: "Still to do",
          },
        },
        approved: {
          title: "Identity verified",
          message: "The check is complete.",
        },
        rejected: {
          title: "Not verified",
          message: "The check did not succeed.",
        },
        refused: {
          title: "Request refused",
          message: "You proved who you are, but your request was not granted.",
        },
        legalRetention: {
          title: "Your data cannot be deleted yet",
          until: "All your data can be deleted from {{date}}.",
        },
        expired: {
          title: "Session ended",
          message: "The check was not finished in time.",
        },
        review: {
          title: "Waiting for review",
          message:
            "The check is done and needs a manual review before a decision.",
        },
        cancelled: {
          title: "Check stopped",
          message: "No identity check was done, and nothing was shared.",
        },
        back: "Back to the overview",
        again: "Verify again",
      },
    },
    people: {
      title: "All people",
      subtitle: "Everyone you sent a check to, on any flow.",
      allFlows: "All flows",
      details: "Details",
    },
    sessions: {
      sealCheckedAgain: "After a reviewer checked the seal again",
      review: {
        reasonRequired: "Give a reason: it is kept in the audit log.",
        reasonTooLong: "Keep the reason to {{max}} characters or fewer.",
      },
      dataRequest: {
        download: "Download the data",
        downloadUntil: "Available until {{date}}",
        downloadClosed: "The download was available until {{date}}.",
      },
      method: "App",
      timeline: "Timeline",
      noEvents: "Nothing recorded yet.",
      identity: {
        audited: "Opening a settled session is recorded in the audit log.",
        reveal: "Show",
        revealPhoto: "Show {{name}}",
        conceal: "Hide",
        photo: "Document photo",
        referencePhoto: "Photo sent with the request",
        noDocument:
          "None: the face was matched against the photo sent with the request",
        selfie: "Selfie",
        documentImage: "Front of the document",
        documentImageBack: "Back of the document",
        none: "No identity: the check did not approve.",
        name: "Name",
        birthDate: "Date of birth",
        nationality: "Nationality",
        dutch: "Dutch",
        notDutch: "Not Dutch",
        bsn: "BSN",
        ageOver: "{{age}} or older",
        ageOverYes: "Yes",
        ageOverNo: "No",
        document: "Document",
        expiryDate: "Document valid until",
        passiveAuth: "Chip authenticity",
        activeAuth: "Chip is not a copy",
        personalData: "Personal data (BRP)",
        faceMatch: "Face match",
        liveness: "Liveness",
        documentCheck: "Document check",
        documentVerdicts: {
          authentic: "Genuine",
          doubtful: "Doubtful",
          fake: "Not genuine",
        },
        documentFields: "Printed data",
        documentZones: "MRZ matches printed text",
        zonesDiffer: "differs in: {{fields}}",
        zoneValues: "MRZ: {{mrz}} · printed: {{printed}}",
        zoneFields: {
          surname: "surname",
          given_names: "given names",
          document_number: "document number",
          date_of_birth: "date of birth",
          date_of_expiry: "expiry date",
          sex: "sex",
          nationality_code: "nationality",
          issuing_state_code: "issuing country",
          personal_number: "BSN",
        },
        checks: {
          valid: "Valid",
          invalid: "Invalid",
          not_performed: "Not performed",
          passed: "Passed",
          failed: "Failed",
        },
      },
      filters: {
        all: "All ({{number}})",
        in_progress: "In progress ({{number}})",
        review: "Needs review ({{number}})",
        verified: "Verified ({{number}})",
        failed: "Failed ({{number}})",
        expired: "Expired ({{number}})",
      },
      retention_one:
        "Personal data is purged {{count}} day after a check ends. The result and the audit trail stay.",
      retention_other:
        "Personal data is purged {{count}} days after a check ends. The result and the audit trail stay.",
      retentionLegal:
        "Personal data of identity checks is kept for at least {{period}} after they end, as the law requires. The result and the audit trail stay.",
      retentionOwnLegal:
        "You see the checks you sent. Personal data of identity checks is kept for at least {{period}} after they end.",
      retentionOwn_one:
        "You see the checks you sent. Personal data is purged {{count}} day after a check ends.",
      retentionOwn_other:
        "You see the checks you sent. Personal data is purged {{count}} days after a check ends.",
      viaApiKey: "API token · {{name}}",
      result: "Result",
      started: "Started",
      duration: "Duration",
      details: "Details of check {{id}}",
      flowVersion: "Flow version",
      fullId: "Reference",
      reason: "Reason",
      completed: "Finished",
      purgeAt: "Personal data purged on",
      expectedSubject: "Expected person",
      expectedSubjectValue:
        "Name and date of birth checked against the document",
      address: {
        title: "Address",
        none: "No address entered.",
        declared:
          "Self-declared: as the person entered it, not checked against a document.",
        verified:
          "Self-declared: the address exists in the Dutch address register (BAG), but is not confirmed as where the person lives.",
        unchecked:
          "Self-declared: the Dutch address register could not be reached to check it.",
        unsupported:
          "Self-declared: only Dutch addresses are checked against a register.",
        registered:
          "Confirmed: the same as the registered address (BRP) the person shared from the Yivi app.",
        registeredMismatch:
          "Differs from the registered address (BRP) the person shared from the Yivi app.",
        registeredTitle: "Registered address (BRP)",
        review: {
          pending:
            "Waiting for a reviewer to confirm the address. The identity check is not affected.",
          confirmed: "A reviewer confirmed the address.",
          rejected:
            "A reviewer rejected the address. The identity check is not affected.",
          lapsed:
            "Nobody reviewed the address in time. The identity check is not affected.",
        },
        openReview: "Open the review",
        tag: {
          pending: "Address in review",
          confirmed: "Address confirmed",
          rejected: "Address rejected",
          lapsed: "Address review lapsed",
        },
        toReview: "Goes to a reviewer",
      },
      diplomas: {
        title: "Diplomas",
        none: "No diploma added.",
        number: "DUO number {{number}}",
        review: {
          pending:
            "Waiting for a reviewer to decide on the diplomas. The identity check is not affected.",
          confirmed: "A reviewer accepted the diplomas.",
          rejected:
            "A reviewer rejected the diplomas. The identity check is not affected.",
          lapsed:
            "Nobody reviewed the diplomas in time. The identity check is not affected.",
        },
      },
      employment: {
        title: "Verzekeringsbericht",
        none: "No Verzekeringsbericht uploaded.",
        statementDate: "Verzekeringsbericht of {{date}}",
        noRelations: "No current employment or benefit in UWV's records",
        employed: "Currently employed: yes",
        notEmployed: "Currently employed: no",
        benefit: "Benefit",
        otherIncome: "Other income",
        payrollTaxNumber: "Payroll tax number {{number}}",
        period: "since {{from}}, last reported {{to}}",
        source:
          "From UWV's Verzekeringsbericht, checked against UWV's seal and the verified name and date of birth. Only the employment current on the statement's date is kept.",
        review: {
          pending:
            "Waiting for a reviewer to decide on the Verzekeringsbericht. The identity check is not affected.",
          confirmed: "A reviewer accepted the Verzekeringsbericht.",
          rejected:
            "A reviewer rejected the Verzekeringsbericht. The identity check is not affected.",
          lapsed:
            "Nobody reviewed the Verzekeringsbericht in time. The identity check is not affected.",
        },
      },
      parts: {
        identity: "Identity",
        kinds: {
          address: "Address",
          diplomas: "Diploma",
          employment: "Verzekeringsbericht",
        },
        state: {
          not_started: "Not started",
          open: "Waiting for the person",
          to_review: "To review",
          done: "Done",
          accepted: "Accepted",
          rejected: "Rejected",
          lapsed: "Review lapsed",
          not_provided: "Not provided",
        },
        summary: {
          needs_review: "Needs review",
          in_progress: "In progress",
          incomplete: "Incomplete",
          complete: "Complete",
        },
      },
      purged: "Personal data purged",
      purgedSubject: "Purged",
      failedBecause: "{{status}} · {{reason}}",
    },
    settings: {
      days_one: "{{count}} day",
      days_other: "{{count}} days",
    },
    webhookState: {
      delivering: "Delivering",
      deliveringCode: "Delivering · {{code}}",
      failing: "Failing · {{code}} since {{since}}",
      failingNoAnswer: "Failing · no answer since {{since}}",
      notConfigured: "Not configured",
    },
    secret: {
      copy: "Copy",
      copied: "Copied",
      done: "I have stored it",
    },
    brands: {
      sections: "Branding",
      sectionOrg: "Your organisation",
      sectionBrands: "Brands for customers ({{count}})",
      title: "Brands",
      hint: "One brand per customer you check people for. A session sent with a brand shows its name, logo and colours on the hosted page, in the mail and in the Idem app. Pick one when you send a session, or pass its id as brandId through the API.",
      add: "Add brand",
      none: "No brands yet.",
      edit: "Edit",
      remove: "Remove",
      removeConfirm: {
        title: "Remove {{name}}?",
        message:
          "Sessions that use this brand show your own branding from then on.",
        confirm: "Remove brand",
      },
      newTitle: "New brand",
      editTitle: "Edit {{name}}",
      editHint:
        "What a person sees in a session with this brand. A field left empty uses your organisation's.",
      namePlaceholder: "The customer's name",
      nameRequired: "A brand needs a name.",
      look: "Look",
      lookHint:
        "What the person sees in the mail, on the hosted page and in the Idem app. Empty uses your organisation's theme.",
      font: "Font",
      orgFont: "Your organisation's",
      colors: {
        primary: "Main colour",
        header: "Header colour",
        headerHint:
          "The top of the hosted page opened as a link (not in an iframe) and of the Idem app's screens. Pick a dark colour: the app ignores a light one.",
        text: "Text",
        surface: "Background",
        link: "Links",
      },
      back: "Back",
      save: "Save brand",
    },
    branding: {
      title: "Your brand",
      hint: "Used in the proofing mail, on the hosted page and in the Idem app, for every flow. A flow can have its own, on its Branding tab.",
      displayName: "Display name",
      displayNameHint:
        "Signs the mail and its subject line. Empty uses the organisation's name.",
      logo: "Logo",
      logoSet: "Current logo",
      noLogo: "No logo: the display name is shown instead",
      logoHint: "PNG, JPEG, GIF or WebP, at most 512 KB.",
      upload: "Upload",
      replace: "Replace",
      removeLogo: "Remove",
      primaryColor: "Primary colour",
      hexColor: "Hex colour",
      orgColor: "Default",
      swatches: {
        green: "Green",
        blue: "Blue",
        red: "Red",
        black: "Black",
      },
      colorInvalid: "Enter a hex colour like #1F5B4A.",
      primaryColorHint:
        "For buttons and the header mark. Text on it is adjusted for contrast.",
      secondaryColor: "Secondary colour",
      secondaryColorHint:
        "Used for step labels and badges in the Idem app and on the hosted page.",
      themeTitle: "House style",
      themeHint:
        "The rest of the organisation's look in the Idem app and on its hosted page: the same options as the organisation's theme. Empty keeps the default design.",
      supportContact: "Support contact",
      supportPlaceholder: "klantenservice@example.nl",
      privacyUrl: "Privacy statement URL",
      privacyPlaceholder: "https://example.nl/privacy",
      hidePoweredBy: "Leave the “Powered by Yivi” line off the hosted page",
      showTheme: "Show this look in the Idem app and on the hosted page",
      showThemeHint:
        "Off: they keep their own look. The proofing mail always uses it.",
      discard: "Discard",
      save: "Save branding",
    },
    legalRetention: {
      title: "Legal retention",
      hint_one:
        "Without a legal period, personal data is purged {{count}} day after a check ends.",
      hint_other:
        "Without a legal period, personal data is purged {{count}} days after a check ends.",
      switch: "We must keep this data by law for a set time",
      switchHint:
        "For example when a sector law requires you to keep proof of identity.",
      keepFor: "Keep for",
      unit: "Unit",
      units: {
        years: "years",
        months: "months",
      },
      period: {
        years_one: "{{count}} year",
        years_other: "{{count}} years",
        months_one: "{{count}} month",
        months_other: "{{count}} months",
      },
      countedFrom: "Counted from the end of each check.",
      amountInvalid:
        "Enter a whole number of at least 1, and at most 50 years.",
      reason: "Reason, shown to the person",
      reasonEn: "English",
      reasonNl: "Nederlands",
      reasonRequired:
        "Give the reason in both languages, at most {{max}} characters each.",
      changes: {
        title: "What this changes",
        keep: "Every flow keeps personal data for at least {{period}}. A flow can keep it longer, not shorter.",
        erase:
          "Delete my data is declined during the {{period}} after a check ends. The person sees the reason and the date their data can be deleted.",
        access: "See my data keeps working.",
      },
      removeConfirm: {
        title: "Remove the legal retention?",
        message_one:
          "Identity checks are then kept only as long as their flow says, or {{count}} day after they end for a flow without its own retention. Every check that ended longer ago than that loses its personal data within the hour, in the wallet and in the proofing service, and Delete my data is no longer declined. This cannot be undone.",
        message_other:
          "Identity checks are then kept only as long as their flow says, or {{count}} days after they end for a flow without its own retention. Every check that ended longer ago than that loses its personal data within the hour, in the wallet and in the proofing service, and Delete my data is no longer declined. This cannot be undone.",
        confirm: "Remove legal retention",
      },
      shortenConfirm: {
        title: "Shorten the legal retention to {{period}}?",
        message:
          "Every identity check that ended more than {{period}} ago, and is past its flow's own retention, loses its personal data within the hour, in the wallet and in the proofing service. This cannot be undone.",
        confirm: "Shorten legal retention",
      },
      discard: "Discard",
      save: "Save",
    },
    dataRequests: {
      title: "Data requests from people",
      intro:
        "Every organisation offers these two, as the GDPR requires. The person proves who they are first: Scan the document, Read the document's chip, Face check (eIDAS Substantial).",
      access: {
        title: "See my data",
        hint: "The person sees what you hold about them, once a reviewer approves.",
        state: "Always on",
      },
      erasure: {
        title: "Delete my data",
        hint: "Available once the legal period below has passed for that person's data.",
        after: "After {{period}}",
        anyTime: "Right away",
      },
      whoDecides: {
        legend: "Who decides",
        review: {
          label: "A reviewer decides every request",
          hint: "Nothing is deleted until someone in Reviews approves it.",
        },
        automatic: {
          label: "Delete automatically when it is certain",
          hint: "Checks proven with the same document are deleted at once. A reviewer decides about checks that match on name or e-mail address only.",
        },
      },
    },
    redirectOrigins: {
      title: "Redirect origins",
      hint: "One per line, such as https://portal.example.com, or https://*.example.com for every subdomain. A hosted page may send its subject back to these origins and be embedded on them.",
      save: "Save",
    },
    reviews: {
      title: "Reviews",
      subtitle:
        "Checks and data requests that wait for a person's decision. Oldest first.",
      notAllowed: "Only admins and members with the reviewer right can review.",
      tabsLabel: "Show",
      alsoDecided: "Already decided in this session",
      decidedAutomatically:
        "Decided automatically by the check, without a reviewer.",
      nextPart: "Next: {{part}}",
      tabs: {
        all: "All",
        checks: "Identity checks",
        steps: "Extra steps",
        data: "Data requests",
        closed: "Closed",
      },
      columns: {
        person: "Person",
        what: "What",
        why: "Why it waits",
        since: "Waiting since",
        outcome: "Outcome",
        closed: "Closed",
        action: "Action",
      },
      review: "Review",
      view: "View",
      reviewOf: "Review {{name}}",
      viewOf: "View {{name}}",
      empty: "Nothing waits for a decision.",
      emptyClosed: "Nothing has been closed yet.",
      identityCheck: "Identity check",
      addressCheck: "Address",
      employmentCheck: "Verzekeringsbericht",
      diplomasCheck: "Diplomas",
      seal: {
        why: "The seal could not be checked when this was uploaded, because the EU trusted lists or the issuer's revocation server could not be reached. Check it again before you decide.",
        unchecked_one:
          "{{count}} file still has an unchecked seal. You can only accept this step once the seal is checked.",
        unchecked_other:
          "{{count}} files still have an unchecked seal. You can only accept this step once every seal is checked.",
        checkAgain: "Check seal again",
        checked: "The seals were checked. The result is shown per file.",
        files_one:
          "{{count}} file went to review because its seal could not be checked at upload",
        files_other:
          "{{count}} files went to review because their seal could not be checked at upload",
        states: {
          waiting: "Seal not checked yet",
          kept: "Seal checked, kept",
          refused: "Refused",
          notChecked: "Never checked",
        },
        reasons: {
          signatureInvalid:
            "The seal does not hold. The file was changed after sealing, or it was not made by the issuer.",
          holderMismatch: "The document is in another person's name.",
          notADocument: "This is not a readable document of the issuer.",
          stale: "The Verzekeringsbericht is older than 30 days.",
          duplicate:
            "The same document was already added, so this copy was not kept.",
        },
      },
      diplomas: {
        title: "Review diplomas",
        whyTitle: "Why this waits for you",
        whyAlways:
          "This flow has a reviewer approve the diplomas. DUO's seal on each extract checked out, and each one names the person.",
        decisionTitle: "Decision",
        confirm: "Accept diplomas",
        reject: "Reject diplomas",
        confirmed: "The diplomas were accepted.",
        rejected: "The diplomas were rejected.",
        lapsed: "Nobody reviewed the diplomas in time.",
      },
      employment: {
        title: "Review a Verzekeringsbericht",
        whyTitle: "Why this waits for you",
        whyAlways:
          "This flow has a reviewer approve every Verzekeringsbericht. This one lists a current job and no benefit or other income.",
        decisionTitle: "Decision",
        confirm: "Accept Verzekeringsbericht",
        reject: "Reject Verzekeringsbericht",
        confirmed: "The Verzekeringsbericht was accepted.",
        rejected: "The Verzekeringsbericht was rejected.",
        lapsed: "Nobody reviewed the Verzekeringsbericht in time.",
      },
      address: {
        title: "Review an address",
        whyTitle: "Why this waits for you",
        why: "The person entered this address themselves. No register confirms that they live there, so a reviewer decides.",
        whyMismatch:
          "This address differs from the registered address (BRP) the person shared from the Yivi app. They may have moved recently, so a reviewer decides.",
        whyAlways:
          "This flow has a reviewer approve every address. The registered address (BRP) the person shared confirms this one.",
        method: "Checked with",
        level: "Assurance level",
        decisionTitle: "Decision",
        confirm: "Confirm address",
        reject: "Reject address",
        confirmed: "The address was confirmed.",
        rejected: "The address was rejected.",
        lapsed: "Nobody reviewed the address in time.",
      },
      requestedBy: "Requested by {{name}}",
      provenWith: {
        idem_app: "Proven with the Idem app",
        yivi_app: "Proven with the Yivi app",
        browser: "Proven in the browser",
        unknown: "Proven",
      },
      why: {
        identity: "Part of it is not signed or sourced",
        address: "Self-declared address, no register confirms it",
        addressMismatch: "Differs from the registered address (BRP)",
        data_access: "A reviewer approves every request to see data",
        data_erasure: "A reviewer approves every request to delete data",
        no_current_employment: "The Verzekeringsbericht lists no current job",
        current_benefit: "The Verzekeringsbericht lists a current UWV benefit",
        alwaysReview: "The flow sends every identity proof to review",
        addressAlways: "The flow sends every address to review",
        employmentAlways: "The flow sends every Verzekeringsbericht to review",
        diplomasAlways: "The flow sends the diplomas to review",
        current_other_income:
          "The Verzekeringsbericht lists other current income without hours worked",
      },
      answerBy: "Answer by {{date}}",
      outcome: {
        approved: "Approved",
        rejected: "Rejected",
        confirmed: "Address confirmed",
        addressRejected: "Address rejected",
        addressLapsed: "Address review lapsed",
        employmentConfirmed: "Verzekeringsbericht accepted",
        employmentRejected: "Verzekeringsbericht rejected",
        employmentLapsed: "Verzekeringsbericht review lapsed",
        diplomasConfirmed: "Diplomas accepted",
        diplomasRejected: "Diplomas rejected",
        diplomasLapsed: "Diplomas review lapsed",
      },
      footer: "Admins and members with the reviewer right see this page.",
      footerWho: "Who has it: <members>Members</members>.",
      back: "Back to reviews",
      decided: {
        by: "Decided by {{name}} · {{when}}",
        at: "Decided · {{when}}",
        reason: "Reason: {{reason}}",
      },
      notWaiting: {
        approved:
          "This request no longer waits for a decision. It was approved.",
        rejected:
          "This request no longer waits for a decision. It was rejected.",
        other: "This request no longer waits for a decision.",
      },
      check: {
        photosTitle: "Photos",
        title: "Review an identity check",
        why: {
          title: "Why this waits for you",
          alwaysReview:
            "This flow has a reviewer approve every identity proof. Look at the automatic checks below before you decide.",
          body: "No signature or register vouches for part of this check, so a person has to check it.",
          no_current_employment:
            "The identity is verified, but the Verzekeringsbericht lists no current job. Check the employment below.",
          current_benefit:
            "The identity is verified, but the Verzekeringsbericht lists a current UWV benefit. Check the employment below.",
          current_other_income:
            "The identity is verified, but the Verzekeringsbericht lists other current income paid without hours worked: a pension, AOW, social assistance, or a final payment. Check the employment below.",
        },
        auto: {
          title: "Checked automatically",
          none: "No automatic check was reported.",
          chipGenuine: "The chip's data is genuine and unaltered",
          chipNotCopy: "The chip is not a copy",
          livePerson: "A live person, not a photo or video",
          faceMatch: "The face matches the document photo",
          passed: "Passed",
          failed: "Failed",
          notPerformed: "Not performed",
        },
        data: {
          title: "Data from the chip",
          expires: "Expires",
          level: "Level reached",
          levelOnceApproved: "{{level}}, once approved",
        },
        decision: {
          title: "Your decision",
          question: "Is what {{name}} sent genuine, and is it theirs?",
          approve: "Yes, approve the check",
          reject: "No, reject the check",
          wrong: "What is wrong",
          wrongOptions: {
            someoneElse: "It is someone else's",
            altered: "It looks altered",
            notAsked: "It is not what was asked for",
            other: "Something else",
          },
          reason: "Reason",
          reasonHint:
            "Required. Kept in the audit log with your name; the person does not see it.",
          choiceRequired: "Choose whether to approve or reject the check.",
          submit: "Decide",
          approveSubmit: "Approve the check",
          rejectSubmit: "Reject the check",
          approved: "The check is approved.",
          rejected: "The check is rejected.",
        },
        own: {
          sent: "You sent this check, so another reviewer decides it.",
          subject: "This check is about you, so another reviewer decides it.",
        },
      },
      dataRequest: {
        asked: "Asked by {{name}} on {{date}}.",
        askedPurged: "Asked on {{date}}.",
        answerBy: "Answer by {{date}} (the GDPR gives one month).",
        who: {
          title: "Who asks",
          provenWith: "Proven with",
          chip: "chip",
          faceMatch: "live face match",
          level: "Level reached",
        },
        found: {
          title: "Data found for this person",
          data_access:
            "Tick what to share. Checks proven with the same document are ticked; the others may be someone else.",
          data_erasure:
            "Tick what to delete. Checks whose name and date of birth were read off a verified chip are ticked, on the same document or another: they are this person's. Untick what must be kept.",
          closed: "What was decided for each check.",
          none: "No other check of this person was found in your organisation.",
          unfinished:
            "A check that never finished has no proven identity to compare: only the e-mail address or the name typed in matches. Tick it only when it is this person's.",
          unfinishedErasure:
            "A check that never finished has no proven identity to compare: only the e-mail address or the name typed in matches. Tick it when it is this person's to delete it too; the rest is deleted when your organisation's retention lapses.",
          heldUntil: "Kept by law until {{date}}",
          held: "A check the law makes you keep cannot be deleted yet, so it cannot be ticked. The request to delete it is declined until the date shown.",
          levels: {
            strong: "Same document",
            probable: "Same name and date of birth",
            email: "Same e-mail address",
            name: "Same name",
          },
          erased: "Deleted",
          approved: "Approved",
          kept: "Kept",
        },
        decision: {
          title: "Your decision",
          data_erasure_one: "Delete {{count}} check.",
          data_erasure_other: "Delete {{count}} checks.",
          data_access_one: "Open the data of {{count}} check for download.",
          data_access_other: "Open the data of {{count}} checks for download.",
          kept_one: "The other {{count}} stays.",
          kept_other: "The other {{count}} stay.",
          erasedAlready_one:
            "{{count}} check was already deleted automatically. Refusing keeps the rest.",
          erasedAlready_other:
            "{{count}} checks were already deleted automatically. Refusing keeps the rest.",
          reason: "Reason",
          reasonHint: "Required. Kept in the audit log with your name.",
          approve_data_erasure_one: "Delete {{count}} check",
          approve_data_erasure_other: "Delete {{count}} checks",
          approve_data_access_one: "Open {{count}} check",
          approve_data_access_other: "Open {{count}} checks",
          refuse: "Refuse the request",
          confirmTitle_one: "Delete {{count}} check?",
          confirmTitle_other: "Delete {{count}} checks?",
          confirmMessage:
            "The personal data in the checks you ticked, and in this request, is deleted at once and cannot be restored. The checks stay as a record without it.",
          approved: "The request is approved.",
          rejected: "The request is refused.",
          restKept: "The rest is kept.",
        },
      },
    },
    developers: {
      title: "Developers",
      subtitle:
        "Everything in the Business Wallet works without setup. Come here only to do the same from your own software: mint a token to call the API, and add an endpoint that receives results.",
      adminOnly: "Only an administrator can see this page.",
      signingApi: {
        title: "Signing API",
        note: "The same API tokens also open the signing API at {{path}}: create a signing request with a PDF and its signers, get each signee's signing link, read the status and download the signed PDF.",
      },
    },
    apiKeys: {
      title: "API tokens",
      nameRequired: "Enter a name.",
      intro:
        "A token lets your software start checks on any flow and read their results. You can show it again here at any time.",
      create: "Create token",
      name: "Name",
      nameHint:
        "So you can tell your tokens apart, for example the system that uses it.",
      created: "Created",
      lastUsed: "Last used",
      neverUsed: "Never",
      empty: "No tokens yet.",
      actions: "Actions",
      revoke: "Revoke",
      revokeNamed: "Revoke {{name}}",
      show: "Show",
      showNamed: "Show {{name}}",
      shownTitle: "Token “{{name}}”",
      shownHint:
        "Store it somewhere safe, such as your backend's secret store. Showing a token is recorded in the audit log.",
      notRevealable: "Cannot be shown",
      notRevealableHint:
        "This token was made before tokens could be shown again. Create a new one and revoke this one to replace it.",
      revokeConfirm: {
        title: "Revoke {{name}}?",
        message:
          "Anything using this token stops working straight away. This cannot be undone.",
      },
      createdTitle: "Copy your token now",
      createdHint:
        "Store the token “{{name}}” somewhere safe, such as your backend's secret store.",
      createdNote: "You can show it again later with Show, next to the token.",
    },
    webhooks: {
      endpoint: "Webhook endpoint",
      formHint:
        "The wallet POSTs a signed event to this URL when a session is verified, fails, expires or has its personal data purged.",
      url: "URL",
      urlPlaceholder: "https://api.example.nl/hooks/yivi-proofing",
      events: "Events",
      save: "Save endpoint",
      delivering: "Delivering",
      failing: "Failing",
      secret: "Signing secret",
      retries: "Retries",
      retriesValue_one:
        "Exponential back-off, up to {{count}} attempt over 24 hours",
      retriesValue_other:
        "Exponential back-off, up to {{count}} attempts over 24 hours",
      queued_one: "{{count}} result queued for retry",
      queued_other: "{{count}} results queued for retry",
      test: "Send test event",
      rotate: "Rotate secret",
      edit: "Edit",
      remove: "Remove",
      rotateConfirm: {
        title: "Rotate the signing secret?",
        message:
          "Events are signed with the new secret from now on, including those waiting for a retry. For 24 hours they also carry a signature made with the old secret, so your receiver keeps working while you switch it to the new one.",
      },
      removeConfirm: {
        title: "Remove the webhook endpoint?",
        message:
          "No more events are sent to it, and the ones waiting for a retry are dropped.",
      },
      secretTitle: "Your signing secret",
      secretHint:
        "Copy it now and store it with your receiver: it is not shown again. Check the Yivi-Signature header with it.",
      recent: "Recent deliveries",
      columns: {
        event: "Event",
        session: "Session",
        response: "Response",
        sent: "Sent",
      },
      defaultBody:
        "No events are sent. Results show on each flow's People tab, through the API and in the audit log.",
      defaultHint:
        "Hosting your own receiver? Add its URL and every signed event is POSTed there, for all flows.",
      useOwn: "Add endpoint",
      noDeliveries: "No events sent yet.",
      queuedTag: "Queued",
      noAnswer: "No answer",
      retrying_one: "attempt {{count}} failed, retrying",
      retrying_other: "{{count}} attempts failed, retrying",
      gaveUp: "gave up",
    },
  },
  identityProofingFlows: {
    title: "Flows",
    subtitle:
      "A flow sets which data is requested and the minimum assurance level. Open a flow to see the people it identified.",
    adminOnly: "Only an admin of this organization can manage proofing flows.",
    notCompletable: "Cannot be sent from the wallet",
    referencePhoto: "Own photo, via API",
    versionShort: "v{{version}}",
    versionLong: "Version {{version}}",
    edit: "Edit flow",
    columns: {
      flow: "Flow",
      assurance: "Assurance",
      people: "People, 30 days",
      preselected: "Preselected",
      members: "Members can use",
      open: "Open",
    },
    open: "Open {{name}}",
    selection: {
      empty: "No flows yet. Create one with New flow.",
      default: "Default",
      members: "Members",
      save: "Save available flows",
    },
    page: {
      notFound: "This flow does not exist.",
      backToFlows: "Back to the flows",
      defaultFlow: "Default flow",
      tabsLabel: "Flow",
      people: "People",
    },
    editTabs: {
      check: "Check",
      branding: "Branding",
      hosted: "Hosted page",
    },
    brand: {
      title: "Brand for this flow",
      hint: "Sessions on this flow show this brand in the mail, on the hosted page and in the Idem app. A session sent with another brand shows that one.",
      label: "Brand",
      org: "Same as the organisation",
      none: "You have no brands yet.",
      override: "When you send a session, you can still pick another brand.",
      manage: "Manage brands in Settings › Branding",
    },
    branding: {
      title: "Branding for this flow",
      hint: "Used in this flow's proofing mail, on its hosted page and in the Idem app, for a person outside the organisation.",
      which: "Which branding",
      same: {
        title: "Same as the organisation",
        noLogo: "no logo",
        change: "Change in Settings › Branding",
      },
      custom: {
        title: "Custom for this flow",
        hint: "For a product with its own name or look. Fields you leave empty use the organisation's.",
      },
      orgEmpty: "Organisation's: empty",
      logoInherited: "The organisation's logo",
      preview: {
        wallet: "Business wallet",
        caption: "Preview",
        mail: "Proofing mail",
        app: "Idem app",
        hosted: "Hosted page",
        appNote:
          "The first screen of the Idem app when the person opens the request.",
        idem: {
          title: "Request",
          heading: "{{party}} wants to verify your identity",
          requestedBy: "Requested by {{org}}",
          expiresIn_one: "This request expires in {{count}} minute.",
          expiresIn_other: "This request expires in {{count}} minutes.",
          theyWillReceive: "They will receive",
          stepByStep:
            "Your details go to the verification service step by step, so you can continue on another device. {{party}} only receives them when you finish. If you stop, they are deleted when this request expires.",
          continue: "Continue",
          decline: "Decline",
          items: {
            documentIdentity:
              "Document identity (name, date of birth, document number, expiry)",
            additionalDetails: "Additional personal details (personal number)",
            facePhoto: "Your face photo from the document chip",
            chipChecks: "Document authenticity checks",
            biometrics: "Face verification result",
            ageOver: "Whether you are {{age}} or older",
            ageCheck: "Whether you are old enough",
            everything: "Everything the app reads from your document",
          },
        },
      },
      dropConfirm: {
        title: "Use the organisation's branding?",
        message:
          "This flow's own display name, logo, colour, support contact and privacy statement URL are deleted. Its mail, hosted page and the Idem app then show the organisation's branding.",
        confirm: "Use the organisation's",
      },
    },
    hosted: {
      title: "Hosted page",
      hint: "The page a person opens from a link or e-mail for this flow.",
      enabled: "Allow sending this flow as a link",
      enabledHint:
        "Members can then pick “Copy a link” or e-mail when they verify a person.",
      followUp: "Follows another flow",
      followUpHint:
        "For a second flow for the same person, right after a first. Its consent screen is then called “One more step”, skips the introduction and the contact, and lists only what this flow collects.",
      locales: "Languages",
      localesHint:
        "The page opens in the language of the request, otherwise in the person's browser language.",
      localesRequired: "Keep at least one language.",
      reasonsMissing:
        "Fill in the reasons in {{languages}} on the Check tab first: every item the flow collects needs one in each language the page offers.",
      openCheck: "Go to the Check tab",
      completion: "When the check ends",
      returnUrl: {
        label: "Return page",
        hint: "Optional. Links for this flow send the person here, unless the request names its own page. It must be on one of the redirect origins under Settings › Data and privacy.",
        placeholder: "https://portal.example.com/verified",
      },
      completions: {
        redirect: {
          title: "Go back to your website",
          hint: "To the address the request came with, else to the return page below. Without either, a thank-you page.",
        },
        done: {
          title: "Always show a thank-you page",
          hint: "Requests can't carry a return address.",
        },
      },
      save: "Save",
      preview: "Preview · first step",
      previewNote: "Uses this flow's branding.",
    },
    versions: {
      title: "Versions",
      hint: "Requests already sent keep the version they started on. Activate an earlier version to roll back.",
      active: "Active",
      activate: "Activate",
    },
    steps: {
      document_capture: "Scan the document",
      nfc_read: "Read the document's chip",
      document_photo: "Photograph the document",
      face_verification: "Face check",
      address: "Enter the address",
      documents: "Upload documents ({{documents}})",
    },
    documents: {
      diploma: "DUO diploma",
      employment: "UWV Verzekeringsbericht",
    },
    bsnPolicies: {
      retrieve: "Keep the full BSN",
      mask: "Keep the last 3 digits",
      omit: "Leave it out",
    },
    assuranceLevels: {
      low: "Low",
      substantial: "Substantial",
    },
    checks: {
      passiveAuth: "The chip's data is genuine and unaltered",
      chipAuth: "The chip is not a copy",
      faceMatch: "The face matches the document photo",
      liveness: "A live person, not a photo or video",
    },
    attributes: {
      dg1: "Name and document details",
      age_over: "Age check",
      dg11: "Personal number (BSN)",
      dg2: "Personal photo from the chip",
      chip_checks: "Chip check results",
      document_image: "Photos of the document",
      selfie: "Selfie",
      biometrics: "Face check scores",
    },
    attributeHints: {
      dg1: "Name, date of birth, nationality, and the document's type, number and expiry date.",
      age_over:
        "Only whether the person is the minimum age or older, worked out from the date of birth on the chip or the document photo. Never the date itself: ticked with Name and document details, those come without the date of birth.",
      dg11: "Only when the chip stores it; many do not.",
      dg2: "The holder's passport photo stored on the chip, shown next to the selfie.",
      chip_checks: "Whether the chip proved genuine and not copied.",
      document_image:
        "The front and back of an ID card or driving licence, and of a passport the front, plus the page with the BSN when the flow keeps the BSN.",
      selfie: "The photo of the person's face taken during the face check.",
      biometrics:
        "How closely the face matched the document photo, and whether it was a live person.",
    },
    kinds: {
      identity: { title: "Identity check" },
      data_access: { title: "See my data" },
      data_erasure: { title: "Delete my data" },
    },
    dataRequests: {
      title: "See my data and Delete my data are always available",
      hint: "Every organisation offers these two GDPR requests. They are not flows you edit.",
      link: "Settings › Data and privacy",
    },
    new: {
      title: "New flow",
    },
    wizard: {
      title: {
        new: "New flow",
        edit: "Edit flow",
      },
      editing: {
        title: "Editing the flow “{{name}}”, version {{version}}",
        hint: "Saving makes version {{next}}, used for every new request. Requests already sent keep version {{version}}.",
      },
      stepsLabel: "Steps",
      stepNames: {
        start: "Start",
        level: "Strength",
        needs: "What you need",
        explain: "Explain to the person",
        create: "Check and create",
        save: "Check and save",
      },
      continue: "Continue",
      back: "Back",
      create: "Create flow",
      save: "Save as version {{version}}",
      name: "Flow name",
      nameHint:
        "The name of this flow, so you and your colleagues can find it. The example suggests one. The person never sees it.",
      info: "More about {{item}}",
      start: {
        title: "What is this flow for?",
        hint: "Pick the example closest to what your customer asked for. It only fills in the next steps: you can change every choice there.",
        templates: {
          age: {
            title: "Age check",
            hint: "Tickets, alcohol, gambling. You learn only that the person is old enough. Without a selfie, someone could use another person’s document.",
            name: "Age check 18+",
            tag: "Idem or Yivi app",
          },
          kyc: {
            title: "Know your customer",
            hint: "Opening an account or contract. Name, document details and a check that the person is the holder.",
            name: "Customer onboarding",
            tag: "Idem or Yivi app",
          },
          employee: {
            title: "New employee",
            hint: "Identity plus a diploma and an employment statement, each checked against its issuer.",
            name: "Employee onboarding",
            tag: "Idem or Yivi app · browser",
          },
          address: {
            title: "Identity and address",
            hint: "Name and an address, a Dutch one checked against the BAG. The document is checked as genuine.",
            name: "Membership sign-up",
            tag: "Idem or Yivi app · browser",
          },
          browser: {
            title: "No app needed",
            hint: "Document photo and selfie in the browser. No strength requirement.",
            name: "Quick identity check",
            tag: "Browser",
          },
          empty: {
            title: "Start from scratch",
            hint: "Only the outcome. Add what you need.",
            name: "New flow",
            tag: "",
          },
        },
      },
      notices: {
        ageYivi: "The Yivi app is off: it only answers 12, 16, 18, 21 and 65.",
        ageYiviAction: "Use 18",
        ageNoSelfie:
          "Anyone holding a genuine document of someone old enough passes, also someone else’s.",
        ageNoSelfieAction: "Add a face check",
        noMailPhoto:
          "This flow cannot be sent by e-mail: the document photo happens on the page the person opens.",
        noMailStep:
          "This flow cannot be sent by e-mail: the address or upload step happens on the page the person opens.",
      },
      needs: {
        title: "What do you need to know about the person?",
        hint: "Tick only what you need. You explain each item to the person in the next step.",
        outcome: {
          title: "The outcome",
          hint: "Passed or failed, and which checks passed. Always included.",
        },
        groups: {
          person: "About the person",
          records: "Proof for your records",
        },
        tags: {
          browser: "Browser · no e-mail",
          chip: "Needs the chip read",
          selfie: "Adds a selfie",
        },
        items: {
          age: {
            title: "That they are old enough",
            hint: "Only yes or no, worked out from the date of birth. Never the date itself.",
            example: "To check you are 18 or older.",
          },
          details: {
            title: "Their name and document details",
            hint: "Name, date of birth, nationality, and the document type, number and expiry date.",
            example: "To put your name on the contract.",
          },
          holder: {
            title: "That they are the document’s holder",
            hint: "A selfie, checked to be a live person and compared with the document photo. You get the result, not the selfie.",
            example: "",
          },
          bsn: {
            title: "BSN",
            hint: "Only when the chip stores it; many do not.",
            example: "To register you with the tax office.",
          },
          address: {
            title: "Their address",
            hint: "Typed by the person after the identity check. A Dutch address is checked against the BAG.",
            example: "To send your order to the right address.",
          },
          diploma: {
            title: "Their diploma",
            hint: "Uploaded as a PDF after the identity check, checked against its seal and the person’s name and date of birth.",
            example: "To check the diploma the job asks for.",
          },
          employment: {
            title: "An employment statement",
            hint: "Uploaded as a PDF after the identity check, checked against its seal and the person’s name and date of birth.",
            example: "To check your income for the contract.",
          },
          chipChecks: {
            title: "Chip check results",
            hint: "Whether the chip proved genuine and not copied.",
            example: "To show the document was checked.",
          },
          faceScores: {
            title: "Face check scores",
            hint: "How closely the face matched, and whether it was a live person. You get the scores, not the selfie.",
            example: "To show it was really you.",
          },
          chipPhoto: {
            title: "Personal photo from the chip",
            hint: "The portrait stored on the chip.",
            example: "To recognise you at the desk.",
          },
          selfie: {
            title: "The selfie",
            hint: "The photo taken during the face check. Only this option keeps the selfie; without it the selfie is removed after the face match.",
            example: "To compare it at the desk.",
          },
          docImages: {
            title: "Photos of the document",
            hint: "Front and back, as photographed. The BSN and signature are blurred unless you turn that off.",
            example: "To keep a copy for the law.",
          },
        },
        notes: {
          detailsAdded:
            "Added for you: a diploma or statement is matched on the name and date of birth.",
          ageOff:
            "Off: an age check withholds the date of birth that a diploma or statement is matched on.",
          holderSubstantial: "Needed for the strength you chose.",
          ageWithDetails:
            "With both ticked, the name and document details come without the date of birth.",
          browserStep:
            "Done in the browser after the identity check: the flow can be shown on screen or sent as a link, not by e-mail.",
        },
        changeStrength: "Change strength",
        records: {
          title: "Also keep proof for your records",
          none: "Chip check results, face scores, the chip photo, the selfie, document photos. Off unless you need them.",
        },
        decides: {
          legend: "Who decides if the check passes?",
          auto: {
            title: "The checks decide",
            hint: "A passed check counts right away. A failed check is rejected.",
          },
          colleague: {
            title: "A colleague approves every identity check",
            hint: "Even a passed check waits in Reviews until a colleague approves it. The person waits too. A failed check is still rejected.",
          },
          alsoApprove: "Also approve each of these by hand",
        },
        age: "At least",
        ageOption: "{{age}} years",
        ageKept:
          "An age this flow already had. A new age can only be 12, 16, 18, 21 or 65, and the Yivi app only answers those.",
        bsn: "How much of the BSN you keep",
      },
      level: {
        title: "Strength: how sure must you be that it is really this person?",
        hint: "Each option is an eIDAS level. Your example already picked the usual one. Click ⓘ for what eIDAS asks and what we check.",
        asks: "eIDAS asks:",
        does: "We check:",
        whyNot: "Why not yet:",
        notYet: "Not available yet",
        recommended: "Recommended for {{example}}",
        items: {
          none: {
            title: "No requirement",
            ref: "No eIDAS level",
            plain:
              "Only the steps you choose run. Nothing is proven about the document.",
            apps: "Any app, or the browser",
            yivi: "",
            asks: "",
            does: "only the steps you chose.",
          },
          low: {
            title: "The document is genuine",
            ref: "eIDAS Low",
            plain:
              "The document is real and unchanged. It does not prove the person holding it is its owner.",
            apps: "Idem app or Yivi app",
            yivi: "",
            asks: "a genuine document.",
            does: "chip read, issuer’s signature checked.",
          },
          substantial: {
            title: "The document is genuine, and the person is its holder",
            ref: "eIDAS Substantial",
            plain:
              "The document is real, and a face check proves the person is its owner.",
            apps: "Idem app or Yivi app",
            yivi: "Yivi app: only with a document added to the app since 24 August 2026, or BRP data loaded with DigiD Substantieel or Hoog.",
            asks: "Low, plus proof that the person holds the document, and steps against someone using a document that is not theirs.",
            does: "chip read, copy check, live selfie matched to the chip photo ({{min}} or more), expired documents refused.",
          },
          high: {
            title: "The issuer confirms the document is still valid",
            ref: "eIDAS High",
            plain:
              "The issuer also confirms the document is still valid. Not available yet.",
            apps: "",
            yivi: "",
            asks: "Substantial, plus the document confirmed as valid by the issuer’s register, and the face compared against an official source.",
            does: "the face is already matched to the chip photo the issuer signed, but checking that the document is still valid needs the issuer’s register, which we have no access to.",
          },
        },
        names: {
          none: "No eIDAS level",
          low: "eIDAS Low · The document is genuine",
          substantial:
            "eIDAS Substantial · The document is genuine, and the person is its holder",
        },
      },
      explain: {
        title: "Explain to the person",
        hint: "Before they start, the person sees each item you asked for and why. Write it for them, in every language your page offers.",
        preview: "Preview",
        reads: "What the person sees before they start",
        mockTitle: "{{org}} wants to check who you are",
        mockHint: "You will share the items below. Each one says why.",
        noReason: "No reason yet",
        nothing:
          "You only receive the outcome, so there is nothing to explain.",
        reason: "Why you need it · {{language}}",
        reasonOptional: "Why you need it · {{language}} (optional)",
        reasonMissing: "Fill in the reason in {{language}} too.",
      },
      edit: {
        overview: "Overview",
        changing: "Changing:",
        done: "Done",
        changes: {
          title: "What changes in version {{version}}",
          none: "No changes yet",
          noneHint:
            "Nothing changed yet. Click Change on a part to edit only that part.",
          keep: "Requests already sent keep version {{version}}.",
          other: "Other settings changed.",
          name: "Name: {{from}} → {{to}}",
          receiveAdded: "You also receive: {{item}}",
          receiveRemoved: "You no longer receive: {{item}}",
          level: "Strength: {{from}} → {{to}}",
          stepAdded: "The person also does: {{step}}",
          stepRemoved: "The person no longer does: {{step}}",
          apps: "People use: {{from}} → {{to}}",
          addonOn: "Turned on: {{addon}}",
          addonOff: "Turned off: {{addon}}",
          docAdded: "Also accepted: {{document}}",
          docRemoved: "No longer accepted: {{document}}",
          countries: "Issued by: {{from}} → {{to}}",
          reasons: "The reasons you give changed.",
          now: "Now: {{text}}",
        },
      },
      how: {
        docFork: {
          legend: "How does the person show their document?",
          chip: {
            title: "Read the chip with their phone",
            hint: "Scan the document, then hold it to the phone. The strongest proof; needs an app.",
          },
          photo: {
            title: "Photograph it in the browser",
            hint: "Front and back, no app needed. Also for documents without a chip.",
          },
          both: {
            title: "Both",
            hint: "Chip read in the app, plus photos of the document in the browser.",
          },
          none: {
            title: "Not at all: compare a selfie with a photo you send",
            hint: "For people whose photo you already have. You send it with each request through the API; only the Idem app; no document data.",
          },
          notPossible: "Not possible here: {{reason}}",
          reasons: {
            level: "Needed for the strength you chose.",
            items: "Needed for what you ticked from the chip.",
            chosen: "You chose to read the chip.",
            photos: "You asked for photos of the document.",
            data: "You asked for data from the document.",
          },
        },
        faceFork: {
          legend: "Where is the selfie taken?",
          app: {
            title: "In the app",
            hint: "Matched against the photo on the chip.",
          },
          browser: {
            title: "In the browser",
            hint: "Matched against the photographed document.",
          },
          appReference: {
            title: "In the Idem app, against a photo you send",
            hint: "Matched against the photo you send with each request through the API, not against the photographed document.",
          },
        },
        apps: {
          legend: "Which apps may the person use?",
          yivi: {
            title: "Yivi app",
            hint: "The person shares their data from the Yivi app.",
          },
          idem: {
            title: "Idem app",
            hint: "The person scans their document with the Idem app.",
          },
          both: "Both ticked: the person picks. At least one stays ticked.",
          notPossible: "Not possible here: {{reason}}",
          yiviBlocks: {
            reference: "Cannot compare a selfie with a photo you send.",
            age: "Only answers the ages 12, 16, 18, 21 and 65.",
          },
          idemBlocks: {
            noStep:
              "Runs no step of this flow: it needs the chip read or a selfie in the app.",
            personalData: "Cannot share BRP data, the only thing you accept.",
          },
        },
        worksIn: {
          both: "People choose the Yivi app or the Idem app.",
          browser: "In the browser. No app needed.",
          idemReference:
            "People need the Idem app: only it compares a selfie with your photo.",
          idemAge:
            "People need the Idem app. To allow the Yivi app too, pick 12, 16, 18, 21 or 65 as the age.",
          idemOff: "People need the Idem app. You turned the Yivi app off.",
          yiviOff: "People need the Yivi app. You turned the Idem app off.",
          yiviOnly:
            "People need the Yivi app: no step of this flow uses the Idem app.",
          yiviPersonalData:
            "People need the Yivi app: this flow accepts only BRP data, which is in the Yivi app.",
        },
        addons: {
          costLabel: "Then:",
          photoToo: {
            title: "Also photograph the document",
            hint: "Front and back in the browser, next to the chip read.",
            cost: "the flow can no longer be sent by e-mail.",
          },
          chipAuth: {
            title: "Check that the chip is not a copy",
            hint: "Active Authentication: refuses a copied chip. Optional in the chip standard, so not every document has it.",
            cost: "a chip without it still passes; it is only skipped.",
          },
          review: {
            title: "A colleague approves every identity check",
            hint: "Even a check that passes waits in Reviews. A failed check is still rejected.",
            cost: "the person waits for a colleague before the check counts.",
          },
          reviewAddress: {
            title: "A colleague approves every address",
            hint: "Also when the BAG confirms it.",
          },
          reviewDiploma: {
            title: "A colleague approves every diploma",
            hint: "Also when its seal and name check out.",
          },
          reviewEmployment: {
            title: "A colleague approves every employment statement",
            hint: "Also when its seal and name check out.",
          },
        },
        retention: "How long do you keep this data?",
        retentionHint: "After this the business wallet erases it.",
        blur: "Blur the BSN and signature on document photos",
        blurHint: "Also blurs the MRZ, as it sometimes holds the BSN.",
        retentionDefault: "Organisation default ({{days}} days)",
        lifetime: "How long the QR code and link stay valid",
        lifetimeHint: "After this the request expires and you send a new one.",
        lifetimeDefault: "Organisation default ({{minutes}} minutes)",
      },
      documents: {
        hints: {
          passport: "Any country.",
          identity_card: "Any country.",
          residence_permit: "With a chip.",
          drivers_license: "Has a chip, but no nationality.",
        },
        personalData: "Personal data from the BRP, with DigiD",
        personalDataInfo:
          "BRP: the Dutch population register. DigiD: the Dutch government login.",
        personalDataHint:
          "For people without a document above. Shared by the Yivi app only.",
        personalDataBlocked:
          "Not possible: this flow does not run in the Yivi app. The Yivi app {{reason}}",
        personalDataWithDocuments:
          "In the Yivi app the person may use this instead. In the Idem app they use one of the documents above.",
        personalDataAlone:
          "With only BRP data the Idem app is off for this flow.",
        issuedBy: "Issued by",
        addPlaceholder: "Add a country…",
        addHint:
          "The country that issued the document. Names in the reader's language.",
      },
      journey: {
        hint: "Each column is one step, read top to bottom: what the person does, which outside service sees it, and what the business wallet keeps.",
        rows: {
          person: "The person",
          service: "Outside service",
          server: "Business wallet",
        },
        gets: "Gets:",
        returns: "Returns:",
        keeps: "Keeps:",
        noService: "None: straight to the business wallet",
        serverName: "Yivi business wallet",
        you: "You",
        youNote:
          "Only what you ticked under What you need reaches you. The business wallet erases everything after {{keep}}.",
        outputs: {
          reviews: {
            title: "Reviews",
            text: "In the wallet: the result and what you asked for.",
            textReview:
              "In the wallet: the result and what you asked for; every check waits for a colleague.",
          },
          api: {
            title: "API",
            text: "The result and what you asked for, read when you ask.",
          },
          webhook: {
            title: "Webhook",
            info: "A message to your own system.",
            text: "Each status change. On approval, also the result.",
          },
        },
        actors: {
          idemOrYivi: "Phone: Idem or Yivi app",
          idem: "Phone: Idem app",
          yivi: "Phone: Yivi app",
          browser: "Browser",
        },
        sealed: "Kept encrypted for {{keep}}, then erased.",
        onlyYivi: "Yivi app only",
        onlyIdem: "Idem app only",
        document: {
          readOrShare:
            "Idem app reads the chip, or the Yivi app shares the document data",
          readOrShareBrp:
            "Idem app reads the chip, or the Yivi app shares the document data, or BRP data loaded with DigiD",
          read: "Scans the document and reads the chip",
          share: "Shares the document data from the Yivi app",
          shareBrp:
            "Shares the document data, or BRP data loaded with DigiD, from the Yivi app",
          shortRead: "Read the chip",
          shortShare: "Share from the Yivi app",
          yiviInstead: "The Yivi app takes the chip read’s place.",
          service: "Yivi verifier",
          serviceInfo: "Checks what the Yivi app shares.",
          gets: "Only the data this flow asks for, from the Yivi app.",
          returns: "The shared data, signed by its issuer.",
          yiviChecks: "Refuses expired documents.",
          yiviChecksSubstantial:
            "Refuses expired documents, and documents added without the issuer’s chip and face check.",
          yiviChecksBrp:
            "BRP data counts only when loaded with DigiD Substantieel or Hoog.",
          checksChip: "Checks the chip’s signature.",
          checksChipCopy: "Checks the chip’s signature and that it is no copy.",
          dropsBirthDate: "Works out the age, then drops the date of birth.",
        },
        photo: {
          action: "Photographs the front and back of the document",
          short: "Photograph the document",
          chosen: "You chose to photograph the document.",
          asked: "You asked for photos of the document.",
          service: "CM.com ID Scan",
          serviceInfo: "Checks photos of a document for signs of forgery.",
          gets: "The document photos.",
          returns: "The fields it read and a genuineness score.",
          returnsBlurred:
            "The fields it read and a genuineness score; photos with the BSN blurred.",
          checks: "Checks the result.",
          keepsPhotos: "Keeps the photos for you.",
        },
        face: {
          action: "Takes a live selfie",
          short: "Take a selfie",
          skippedInYivi:
            "In the Yivi app the face was already matched when the document was added.",
          reasons: {
            level: "Needed to show the person is the holder.",
            reference: "You chose to compare with your own photo.",
            holder: "You want to know they are the holder.",
            results: "You asked for face check results.",
          },
          serviceApp: "Third-party face check",
          serviceAppInfo:
            "A third party checks that the person is live and compares the selfie with the chip photo.",
          serviceBrowser: "CM.com ID Scan",
          serviceBrowserInfo:
            "Checks photos of a document, and compares the selfie with them.",
          getsChip: "The selfie, and from the business wallet the chip photo.",
          getsReference:
            "The selfie, and from the business wallet the photo you sent.",
          getsBrowser: "The selfie, in the same scan as the document.",
          returns: "A match score, and whether the person is live.",
          keepsApp: "Deleted 15 minutes after the check ends.",
          keepsScores: "Keeps the scores.",
          keepsPhotos: "Keeps the face photos, as you chose.",
          dropsPhotos: "Removes the face photos once the match ran.",
        },
        address: {
          action: "Types their address",
          short: "Type the address",
          actionBoth:
            "Types their address, or shares the registered one from the Yivi app",
          shortBoth: "Type or share the address",
          actionYivi: "Shares their registered address",
          shortYivi: "Share the address",
          why: "You asked for their address.",
          service: "BAG",
          serviceInfo: "The Dutch address register.",
          gets: "Postal code and house number, Dutch addresses only.",
          returns: "The addresses at that number.",
          server: "Keeps the address for {{keep}}, then erases it.",
        },
        upload: {
          diploma: {
            action: "Uploads their diploma as a PDF",
            short: "Upload the diploma",
            why: "You asked for their diploma.",
          },
          employment: {
            action: "Uploads their employment statement as a PDF",
            short: "Upload the statement",
            why: "You asked for an employment statement.",
          },
          service: "Issuer’s certificate service",
          gets: "Only the signing certificate’s serial number.",
          returns: "Whether the certificate is still valid.",
          server:
            "Checks the seal and the name. Keeps it for {{keep}}, then erases it.",
        },
      },
      review: {
        headingNew: "You are creating a flow that checks {{checks}}",
        headingEdit: "You are editing a flow that checks {{checks}}",
        checks: {
          identity: "identity",
          age: "age",
          selfie: "a live selfie",
          address: "the address",
          diploma: "the diploma",
          employment: "the employment",
          nothing: "nothing yet",
        },
        story: {
          label: "What this flow does",
          person: "The person {{steps}}.",
          nothing: "The person does nothing.",
          stepJoin: ", then ",
          and: " and ",
          apps: {
            both: "They use the Yivi app or the Idem app.",
            browser: "No app needed.",
            idem: "They need the Idem app.",
            yivi: "They need the Yivi app.",
          },
          receive: "You receive the outcome, {{items}}.",
          receiveOnly: "You receive only the outcome.",
          decidesAuto: "The checks decide.",
          decidesColleague: "A colleague approves every check.",
          erased: "Everything is erased after {{keep}}.",
        },
        problems: "Fix this first",
        problemReason: "Give the person a reason for: {{item}}.",
        problemCount_one: "1 thing to fix before you can create this flow.",
        problemCount_other:
          "{{count}} things to fix before you can create this flow.",
        problemCountEdit_one: "1 thing to fix before you can save.",
        problemCountEdit_other: "{{count}} things to fix before you can save.",
        change: "Change",
        done: "Done",
        changeLabel: "Change {{part}}",
        receive: {
          title: "What you receive",
          hint: "The result of each check, in Reviews and through the API.",
          outcome: "The outcome",
          outcomeDetail:
            "Approved, rejected with the reason, or waiting for a colleague. With each check and whether it passed.",
          outcomeReview:
            "Approved, rejected with the reason, or waiting for a colleague (you asked to approve every check). With each check and whether it passed.",
          levelMust:
            "Every check for “{{level}}” must pass, or the check is rejected.",
          details: {
            age: "Yes or no: whether the person is at least the age you chose.",
            details:
              "Name, date of birth, nationality, and the document type, issuing country and expiry date.",
            detailsNoBirthDate:
              "Name, nationality, and the document type, issuing country and expiry date. Without the date of birth, as you also ask the age check.",
            holder:
              "Whether the selfie matched the document and was a live person: passed or failed.",
            bsn: "The BSN, when the chip has it, as your BSN setting allows.",
            address:
              "The address the person typed, and whether the BAG confirmed it (Dutch addresses).",
            diploma:
              "The diploma, and whether its seal and the name and date of birth match.",
            employment:
              "The employment statement, and whether its seal and the name and date of birth match.",
            chipChecks: "Each chip check and its result: genuine data.",
            chipChecksCopy:
              "Each chip check and its result: genuine data, not a copy.",
            faceScores: "The face match score and the liveness result.",
            chipPhoto: "The portrait from the chip.",
            selfie: "The selfie taken during the face check.",
            docImages:
              "Front and back of the document, the BSN and signature blurred unless you turn that off.",
          },
          apps: { idem: "Idem app:", yivi: "Yivi app:" },
          idem: {
            checks: "The app runs these checks during the session.",
          },
          yivi: {
            personalData:
              "With BRP data: the name, the date of birth and whether the person is Dutch. No document.",
            holder:
              "No face check during the session: the face or the identity was checked when the document or the BRP data was added to the app.",
            holderDocument:
              "No face check during the session: the face was checked when the document was added to the app.",
            address:
              "The registered address from the BRP, shared from the app, instead of an address the person types. If it isn't in the app yet, the person adds it there first.",
            noSelfie:
              "Not shared: the Yivi app does not keep the selfie or the scores after its face match.",
            notShared: "Not shared: this is not in the Yivi app.",
            bsnBrp: "The BSN only with BRP data.",
            appPhoto: "The passport photo from the document in the app.",
            issuerChecks:
              "The chip check the issuer ran when the document was added to the app. None with BRP data, as there is no document.",
            issuerChip:
              "The issuer ran the chip checks when the document was added to the app, not during the session.",
            issuerChipFace:
              "The issuer ran the chip and face checks when the document was added to the app, not during the session.",
            digid:
              "With BRP data there is no document: DigiD checked the identity when the data was loaded.",
          },
          notReceived: "You do not receive",
          nothing: "Any personal data: only the outcome.",
          onlyAge:
            "The name or the date of birth: only whether they are old enough.",
          selfie: "The selfie itself (turn on under Proof for your records).",
          photos:
            "The photos of the document (turn on under Proof for your records).",
          chipPhoto:
            "The photo from the chip (turn on under Proof for your records).",
        },
        apps: {
          title: "Apps",
          yiviNoFaceCheck:
            "The Yivi app runs no face check during the session. Below Substantial a document added to the app before 24 Aug 2026 passes without any face check; choose Substantial or turn the Yivi app off to rule that out.",
          yiviCannot: "The Yivi app does not give you: {{items}}.",
          idemCannot: "The Idem app does not read BRP data.",
        },
        strength: {
          title: "Strength",
          required: "Required by the strength",
          passiveAuth: "The chip’s data is genuine and unaltered",
          expired: "Expired documents are refused",
          chipAuth: "The chip is not a copy",
          faceMatch: "The face matches the document photo ({{threshold}})",
          liveness: "A live person, not a photo or video",
        },
        threshold: {
          looser: "looser · {{value}}",
          standard: "standard · {{value}}",
          stricter: "stricter · {{value}}",
        },
        person: {
          title: "What the person does, and where the data goes",
        },
        extra: {
          title: "Extra checks",
          hint: "Not every organisation needs these. Only the ones that fit your choices are shown.",
        },
        decides: {
          title: "Who decides if the check passes",
          auto: "The checks decide",
          colleague: "A colleague approves every identity check",
          alsoApproved: "Also approved by hand: {{items}}",
          items: {
            reviewAddress: "the address",
            reviewDiploma: "the diploma",
            reviewEmployment: "the employment statement",
          },
        },
        documents: {
          title: "Documents the person may use",
          none: "None yet",
          issuedBy: "Issued by: {{countries}}",
        },
        privacy: {
          title: "Privacy",
          retention: "Personal data kept for {{keep}}, then erased.",
          bsn: {
            omit: "BSN left out.",
            mask: "Only the last 3 digits of the BSN kept.",
            retrieve: "The full BSN kept.",
          },
          blurOn: "BSN and signature blurred on Dutch document photos.",
          blurOff: "Document photos kept as taken, BSN visible.",
          keepFace: "Face photos kept after the match.",
          dropFace: "Face photos removed after the match.",
        },
        sending: {
          title: "Sending",
          api: "Only through the API, to an external person: the request must carry the photo to compare with.",
          pagePhoto:
            "On screen or as a link. Not by e-mail: the document photo runs on the page the person opens.",
          pageStep:
            "On screen or as a link. Not by e-mail: the address or upload step runs on the page the person opens.",
          any: "On screen, as a link, or by e-mail.",
          qr: "The QR code and link stay valid for {{time}}.",
          qrDefault:
            "The QR code and link stay valid for the organisation default ({{time}}).",
        },
        explain: {
          title: "Explain to the person",
          none: "Nothing to explain: you only receive the outcome.",
        },
      },
      summary: {
        title: "Your flow so far",
        hint: "Updates as you choose.",
        journey: "The flow, and where data goes",
        server: "Business wallet",
        you: "You",
        youNote: "Reviews, API and webhook. Erased after {{keep}}.",
        receive: "You receive",
        outcome: "The outcome, and which checks passed",
        worksIn: "Works in",
        strength: "Strength",
      },
      apps: {
        browser: "the browser",
        yivi: "the Yivi app",
        idem: "the Idem app",
        or: " or ",
      },
      orgDefaultTime: "the organisation default",
      errors: {
        name: "Give the flow a name.",
        steps:
          "The flow has no step: tick something under What you need, or pick how the person shows their document.",
        identity:
          "A diploma or employment statement needs the name and date of birth: tick Their name and document details.",
        assuranceLevel:
          "This flow cannot reach the strength you chose: pick another under Strength.",
        documentTypes: "Accept at least one document.",
        issuingCountries: "Add at least one country, or accept any country.",
        faceMatchThreshold: "Pick a face match threshold the strength allows.",
        ageOver: "Enter a whole number of years from 1 to 120.",
        apps: "The Idem app has nothing to do in this flow: untick it under What the person does.",
        appsNeeded:
          "Reading the chip and a selfie in the app need an app: tick the Yivi app, the Idem app or both.",
        personalDataYivi:
          "BRP data is shared by the Yivi app alone: let the flow run in it, or untick BRP data.",
        personalDataDocument:
          "The Idem app shares no BRP data: accept a document too, or untick the Idem app.",
        personalDataAge:
          "With BRP data and a document photo the age check cannot work: the photo is tied to the person by the date of birth, which an age check does not keep.",
        noApp:
          "No app can run this flow: the chip and face checks need the Idem app, and the Idem app shares no BRP data. Accept a document too.",
        reasons: "Give a reason for each item you need, in every language.",
      },
    },
    editor: {
      orgDefault: "Organisation default",
      steps: {
        minutes_one: "{{count}} minute",
        minutes_other: "{{count}} minutes",
      },
      documents: {
        title: "Which documents",
        hint: "A document that is not ticked is refused.",
        types: "Document types",
        passport: "Passport",
        identity_card: "Identity card",
        residence_permit: "Residence permit",
        drivers_license: "Dutch driving licence",
        personal_data: "Personal data (BRP, with DigiD)",
        personalDataHint:
          "Works in the Yivi app only: name and date of birth from the BRP, loaded with DigiD. A document photo is checked against them. In the Idem app the person has one of the document types above read.",
        personalDataLock: "Only when the Yivi app is ticked under Apps.",
        countries: "Issuing countries",
        any: "Any country",
        only: "Only these countries",
        add: "Add a country",
        addPlaceholder: "Add a country",
        addHint: "Pick from the list of countries that issue documents.",
        remove: "Remove {{country}}",
        removeLabel: "Remove",
      },
      checks: {
        threshold: {
          label: "Face match threshold",
          hint: "How closely the selfie must match the photo on the chip. Higher rejects more look-alikes, and more real holders.",
          floor: "At least {{min}} for {{level}}",
          recommended: "The mark at {{min}} is the recommended minimum.",
          warningLabel: "Below {{min}} is not recommended",
          warning:
            "Below {{min}} is not recommended: more people who are not the document's holder get through.",
        },
      },
      privacy: {
        retentionSeconds_one: "{{count}} second",
        retentionSeconds_other: "{{count}} seconds",
      },
      countries: {
        EUE: "European Union (laissez-passer)",
        GBD: "British overseas territories citizen",
        GBN: "British National (Overseas)",
        GBO: "British overseas citizen",
        GBP: "British protected person",
        GBS: "British subject",
        UNA: "United Nations specialised agency",
        UNK: "United Nations mission in Kosovo (UNMIK)",
        UNO: "United Nations",
        XCC: "Caribbean Community (CARICOM)",
        XES: "Organisation of Eastern Caribbean States",
        XMP: "Mercosur",
        XOM: "Sovereign Military Order of Malta",
        XPO: "Interpol",
      },
    },
  },
  reviewLink: {
    reviewingAs: "Reviewing as {{name}} · link valid until {{until}}",
    done: "Nothing of this session waits for you any more. You can close this page.",
    invalid:
      "This review link is unknown or has expired. Ask for a new one in your own system.",
    error: "The review could not be loaded. Try again in a moment.",
  },
  proofLink: {
    notFound: "This link does not exist, or it was removed.",
    decline: "Decline",
    declineConfirm: {
      title: "Decline this request?",
      message:
        "{{organization}} does not get your data, and this link stops working. To verify later, ask {{organization}} for a new link.",
      confirm: "Decline",
      back: "Go back",
    },
    errors: {
      unavailable:
        "This link can't be used right now. Contact the organisation that sent it to you.",
      sessionOver:
        "This session has ended. Ask the organisation that sent you this link for a new one.",
    },
    redirecting: "Taking you back…",
    poweredBy: "Powered by Yivi",
    ended: {
      started_one:
        "It was not finished within {{count}} minute, so nothing was shared with {{name}}.",
      started_other:
        "It was not finished within {{count}} minutes, so nothing was shared with {{name}}.",
      timedOut:
        "It was not finished in time, so nothing was shared with {{name}}.",
      notStarted:
        "It was not started in time, so nothing was shared with {{name}}.",
      retryTitle: "Want to try again?",
      retryHint: "Ask {{name}} for a new link.",
    },
    dataRequest: {
      data_access: {
        intro:
          "You are asking {{organization}} what data is held about you. First confirm who you are.",
        inReview:
          "Your request was sent to {{organization}} for review. Open this link again later to see the outcome.",
      },
      data_erasure: {
        intro:
          "You are asking {{organization}} to delete your data. First confirm who you are.",
        inReview:
          "Your request was sent to {{organization}} for review. Open this link again later to see the outcome.",
      },
      erased: "Your data was deleted.",
      erasedPartly_one:
        "We deleted the data we could link to you for certain. {{count}} earlier request we could not link to you for certain was kept. Its data is deleted when {{organization}}'s retention period ends.",
      erasedPartly_other:
        "We deleted the data we could link to you for certain. {{count}} earlier requests we could not link to you for certain were kept. Their data is deleted when {{organization}}'s retention period ends.",
      keptByLaw_one:
        "{{count}} identity check is kept until {{date}}, because the law requires {{organization}} to keep it. It is deleted then.",
      keptByLaw_other:
        "{{count}} identity checks are kept until {{date}}, because the law requires {{organization}} to keep them. They are deleted then.",
      refused: {
        reviewer:
          "{{organization}} refused your request. Contact them if you want to know why.",
        lapsed:
          "{{organization}} did not answer your request within a month. Ask them for a new link.",
        paused:
          "{{organization}} could not handle your request just now. Ask them for a new link later.",
        law: "{{organization}} is required by law to keep your data, so it was not deleted.",
      },
      download: "Download my data",
      downloadUntil: "Available until {{date}}.",
      downloadExpired: "The download is no longer available.",
    },
  },
  vog: {
    title: "Submit your VOG",
    subtitle:
      "{{org}} asks its members to hold a valid certificate of conduct (VOG).",
    loading: "Opening your VOG submission…",
    forEmail: "For {{email}}",
    completing: "Recording…",
    submitError: "Could not check your VOG: {{message}}",
    linkNotFoundTitle: "This link no longer works",
    linkNotFoundBody:
      "VOG links expire, a newer one replaces an older one, and a link stops working once a valid VOG is on file. Ask an admin of the organization for a fresh link, or start it from the wallet.",
    errorTitle: "Could not open this link",
    errorBody: "{{message}}",
    doneHint:
      "{{org}} has recorded the outcome. You can close this page or go to the wallet.",
    goToApp: "Go to the wallet",
    identity: {
      heading: "Confirm your identity first",
      hint: "A VOG check matches the name and date of birth on the document against your identity, and {{org}} has no verified identity for you yet. Scan the code with your wallet to confirm who you are; you can upload your VOG right after.",
      start: "Confirm my identity",
      combinedHeading: "Or do both in one go",
      combinedHint:
        "{{org}} also accepts the pbdf.vog credential. Disclose your identity and your VOG from your wallet in a single scan.",
      combinedStart: "Confirm identity and share VOG",
      combinedDone: "Your identity is confirmed and your VOG has been checked",
    },
    upload: {
      heading: "Upload your VOG",
      hint: "Checked live against validatie.nl and matched against your identity on file. The PDF itself is never stored - only the outcome is.",
      chooseFile: "Choose a PDF",
      uploading: "Checking your VOG…",
    },
    credential: {
      heading: "Or disclose it from your wallet",
      hint: "{{org}} also accepts the pbdf.vog credential. It is issued by Stichting Privacy by Design about a VOG it validated at issuance, not a live statement from Justis.",
      start: "Disclose from wallet",
    },
    result: {
      valid: "Your VOG is valid.",
      rejected:
        "This document could not be validated as a genuine, current VOG.",
      mismatch:
        "The name or date of birth on this VOG does not match your identity on file.",
      insufficientScope: "This VOG does not cover everything {{org}} requires.",
      tooOld: "This VOG is older than {{org}} accepts.",
    },
    banner: {
      none: "{{org}} requires a VOG (certificate of conduct) from you.",
      expiring: "Your VOG for {{org}} expires on {{date}}.",
      expired: "Your VOG for {{org}} expired on {{date}}.",
      rejected: "Your last VOG submission for {{org}} was not accepted.",
      recheckRequired:
        "{{org}}'s VOG requirements changed; please submit a new VOG.",
      requested: "{{org}} has asked you to submit a VOG.",
      action: "Submit VOG",
      error: "Could not open your VOG link: {{message}}",
    },
  },
  dashboard: {
    greeting: {
      morning: "Good morning, {{name}}",
      afternoon: "Good afternoon, {{name}}",
      evening: "Good evening, {{name}}",
    },
    viewMembers: "View members",
    todo: {
      title: "To do",
      hint: "Things across the Business Wallet that need you.",
      empty: "Nothing needs you right now.",
      error: "Could not load member insights: {{message}}",
      reviews_one: "{{number}} request waits for your decision",
      reviews_other: "{{number}} requests wait for your decision",
      reviewsDetail:
        "Identity checks and data requests that need a person to decide.",
      openReviews: "Open Reviews",
      notIdentified_one: "{{count}} member has not identified",
      notIdentified_other: "{{count}} members have not identified",
      notIdentifiedDetail:
        "Members need to identify before they can act for {{org}}.",
      vogAttention_one: "{{count}} member has a VOG that needs attention",
      vogAttention_other: "{{count}} members have a VOG that needs attention",
      vogAttentionDetail:
        "Missing, requested, rejected, expired or to be redone.",
    },
    waiting: {
      title: "Waiting on others",
      hint: "Nothing for you to do yet.",
      empty: "You are not waiting on anyone.",
      unfinished_one: "{{number}} identity check not finished",
      unfinished_other: "{{number}} identity checks not finished",
      unfinishedDetail: "The people have not completed them yet.",
      forAdmin_one: "{{number}} request waiting for an admin",
      forAdmin_other: "{{number}} requests waiting for an admin",
      forAdminDetail: "An admin has to decide on them.",
      openOverview: "Open overview",
    },
    orgDetails:
      "Organisation details, KVK number and digital address are in <settings>Settings › Organisation</settings>.",
  },
  access: {
    notMember: "You are not a member of this organization.",
    notExist: "This organization does not exist.",
  },
  notFound: {
    title: "Page not found",
    body: "The page you're looking for doesn't exist or may have moved.",
    home: "Back to home",
    back: "Go back",
  },
  error: {
    title: "Something went wrong",
    body: "An unexpected error occurred. Try reloading the page, or head back home.",
    reload: "Reload page",
    home: "Back to home",
  },
  toasts: {
    attestationHeldRecheckedSame:
      "Status re-checked: this credential is unchanged",
    attestationHeldRechecked: "Status re-checked: this credential changed",
    dismiss: "Dismiss",
    error: "Something went wrong. Please try again.",
    walletNotActive:
      "This wallet is suspended or revoked. You can still read and export everything, but nothing can be changed.",
    invitationSent: "Invitation sent",
    invitationResent: "Invitation resent",
    invitationRevoked: "Invitation revoked",
    memberUpdated: "Member updated",
    memberRemoved: "Member removed",
    identitySettingsSaved: "Re-identification settings saved",
    identificationRequested_one: "Identification requested",
    identificationRequested_other:
      "Identification requested from {{count}} members",
    screeningSettingsSaved: "VOG screening settings saved",
    vogRequested_one: "VOG requested",
    vogRequested_other: "VOG requested from {{count}} members",
    organizationUpdated: "Organization updated",
    organizationDeleted: "Organization deleted",
    testModeOn: "{{name}} is now in test mode",
    testModeOff: "{{name}} is now live",
    departmentAdded: "Department added",
    departmentRenamed: "Department renamed",
    departmentDeleted: "Department deleted",
    mandateGranted: "Mandate granted",
    euPoaIssued_one: "EU power of attorney issued",
    euPoaIssued_other: "{{count}} EU powers of attorney issued",
    euPoaPartlyIssued:
      "Not issued: {{powers}}. The other powers were issued; issue these again.",
    mandateRevoked_one: "Mandate revoked",
    mandateRevoked_other: "{{count}} mandates revoked",
    mandateRevocationScheduled_one: "Revocation scheduled",
    mandateRevocationScheduled_other:
      "Revocation scheduled, {{count}} mandates affected",
    qerdsMessageSent: "Message sent",
    qerdsInboxChecked_one: "{{count}} new message received",
    qerdsInboxChecked_other: "{{count}} new messages received",
    qerdsContactAdded: "Contact added",
    qerdsContactDeleted: "Contact deleted",
    postguardKeySaved: "API key saved",
    postguardKeyRemoved: "API key removed",
    postguardEncryptionKeySaved: "Encryption key saved",
    postguardEncryptionKeyRemoved: "Encryption key removed",
    postguardFileSent: "Encrypted file sent",
    postguardNotificationsSaved: "Notification settings saved",
    attestationSchemaCreated: "Schema created",
    attestationRulebookImported: "Rulebook imported",
    attestationSchemaUpdated: "Schema updated",
    attestationSchemaDeleted: "Schema deleted",
    attestationTemplateCreated: "Template created",
    attestationTemplateUpdated: "Template updated",
    attestationTemplateDeleted: "Template deleted",
    verificationTemplateCreated: "Check template created",
    verificationTemplateDeleted: "Check template deleted",
    attestationKeyCreated: "Key added",
    attestationHeldDeleted: "Credential removed",
    attestationKeySuspended: "Key suspended",
    attestationKeyRevoked: "Key revoked",
    attestationIssued: "Attestation issued",
    attestationRevoked: "Attestation revoked",
    attestationOfferCancelled: "Offer cancelled",
    credentialOfferAccepted: "Credential added to the wallet",
    credentialOfferDeclined: "Offer declined",
    credentialOfferUsed:
      "This offer can no longer be accepted. Ask the sender for a new one.",
    credentialRequestSent: "Credential request sent",
    requestTemplateSaved: "Template saved",
    requestTemplateDeleted: "Template deleted",
    credentialRequestApproved: "Credentials shared",
    credentialRequestDeclined: "Request declined",
    emailSettingsSaved: "E-mail settings saved",
    emailTestSent: "Test e-mail sent",
    slackSettingsSaved: "Slack settings saved",
    slackTestSent: "Test notification sent",
    teamsSettingsSaved: "Microsoft Teams settings saved",
    teamsTestSent: "Test notification sent",
    cscSettingsSaved: "Signing provider settings saved",
    identityProofingFlowCreated: "Flow created",
    identityProofingFlowsSaved: "Available flows saved",
    identityProofingFlowVersionSaved: "Version {{version}} saved and active",
    identityProofingFlowVersionActivated: "Version {{version}} is active",
    identityProofingMailNotSent:
      "Request created, but the mail could not be sent. Check this organization's mail settings.",
    identityProofingRequestSent: "Request sent",
    identityProofingSettingsSaved: "Settings saved",
    identityProofingBrandingSaved: "Branding saved",
    identityProofingBrandSaved: "Brand saved",
    identityProofingBrandRemoved: "Brand removed",
    identityProofingHostedSettingsSaved: "Hosted page settings saved",
    identityProofingApiKeyRevoked: "API token revoked",
    identityProofingWebhookSaved: "Webhook saved",
    identityProofingWebhookRemoved: "Webhook removed",
    identityProofingWebhookTestQueued: "Test event queued",
    notificationSettingsSaved: "Notification settings saved",
    provisioningSettingsSaved: "Directory sync settings saved",
    provisioningSyncCompleted: "Directory sync completed",
    mailTemplateSaved: "Mail template saved",
    mailTemplateReset: "Mail template reverted to the default",
    issuerSettingsSaved: "Issuer settings saved",
    onboardingAttestationsUpdated: "Onboarding attestations updated",
    wscaActivated: "Holder wallet activated",
    wscaRotated: "Wallet secret rotated",
    walletUnitRevoked: "Wallet unit revoked",
    walletUnitActivated: "New wallet unit activated",
    themeSaved: "Wallet theme updated",
    avatarSaved: "Profile photo saved",
    avatarRemoved: "Profile photo removed",
  },
  members: {
    title: "Members",
    subtitle: "Organization members",
    count_one: "{{count}} member",
    count_other: "{{count}} members",
    invite: "Invite member",
    adminOnly: "Only organization admins can view members.",
    loadError: "Could not load members: {{message}}",
    columns: {
      member: "Member",
      status: "Status",
      vog: "VOG",
      actions: "Actions",
    },
    unassigned: "—",
    active: "Active",
    pending: "Pending",
    verified: "Verified",
    verifiedOn: "Verified on {{date}}",
    identity: {
      never: "Never identified",
      verified: "Identified",
      dueSoon: "Due soon",
      overdue: "Overdue",
      requested: "Requested",
      dueOn: "Re-identify before {{date}}",
      requestedOn: "Requested on {{date}}",
      neverHint:
        "This member has not proved their identity since this feature shipped.",
    },
    vog: {
      notRequired: "No VOG required",
      none: "VOG required",
      valid: "VOG valid",
      expiring: "VOG expiring",
      expired: "VOG expired",
      rejected: "VOG rejected",
      recheckRequired: "VOG re-check required",
      requested: "VOG requested",
      validUntil: "Valid until {{date}}",
      expiredOn: "Expired on {{date}}",
      requestedOn: "Requested on {{date}}",
    },
    memberType: {
      employee: "Employee",
      external: "External",
    },
    select: "Select {{name}}",
    selectAll: "Select all members on this page",
    selectedCount_one: "{{count}} selected",
    selectedCount_other: "{{count}} selected",
    clearSelection: "Clear selection",
    requestIdentification: "Request identification",
    requestVog: "Request VOG",
    resend: "Resend",
    revoke: "Revoke",
    search: "Search by name, email, role, department…",
    reset: "Reset",
    summary: "{{active}} active · {{pending}} pending",
    results_one: "{{count}} result",
    results_other: "{{count}} results",
    filters: {
      all: "All",
      active: "Active",
      pending: "Pending",
    },
    empty: "No members yet.",
    noMatch: "No members match your search.",
    pager: {
      page: "Page {{page}} of {{pages}}",
      previous: "Previous",
      next: "Next",
    },
  },
  auditLog: {
    title: "Audit log",
    subtitle:
      "Every issuance, disclosure, signature and configuration change is recorded.",
    filter: "Filter",
    export: "Export",
    detailHidden:
      "You see changes to the organisation's settings. Who acted, what changed and everything about people is visible to admins only.",
    hiddenActor: "Hidden",
    loadError: "Could not load the audit log: {{message}}",
    loadMore: "Load more",
    empty: "No activity has been recorded yet.",
    system: "System",
    apiKeyActor: "API token {{prefix}}…",
    hostedLinkActor: "Subject, through a hosted link",
    reviewLinkActor: "Review link of API token {{prefix}}…",
    adminActor: "An admin",
    columns: {
      when: "When",
      actor: "Actor",
      action: "Action",
      target: "Target",
      subject: "Subject",
      details: "Details",
    },
    noSubject: "—",
    detailsToggle: "Details of {{action}} on {{when}}",
    noDetails: "No further details were recorded.",
    fields: {
      method: "Method",
      assuranceLevel: "Assurance",
      eidasLevel: "eIDAS level",
      errorCode: "Reason",
      ipsStatus: "Proofing service status",
    },
    targets: {
      organization: "Organization",
      export: "Data export",
      member: "Member",
      department: "Department",
      mandate: "Mandate",
      user: "User",
      qerdsMessage: "Secure message",
      qerdsAddress: "Digital address",
      qerdsContact: "Contact",
      walletInstance: "Wallet",
      walletUnit: "Wallet unit",
      wscaAccount: "Holder wallet",
      walletRepresentation: "Representation",
      kvkRegistration: "KVK registration",
      postguardKey: "PostGuard API key",
      postguardEncryptionKey: "PostGuard encryption key",
      postguardFile: "PostGuard file",
      postguardSettings: "PostGuard settings",
      attestationSchema: "Attestation schema",
      attestationTemplate: "Attestation template",
      issuedAttestation: "Issued attestation",
      attestationKey: "Attestation key",
      heldAttestation: "Received credential",
      credentialOffer: "Incoming credential offer",
      orgEmailSettings: "Email settings",
      orgEmailTemplate: "Mail template",
      orgIssuerSettings: "Issuer settings",
      orgThemeSettings: "Theme settings",
      orgOnboardingAttestations: "Onboarding attestations",
      orgNotificationSettings: "Notification settings",
      orgIdentitySettings: "Re-identification settings",
      orgScreeningSettings: "VOG screening settings",
      orgSlackSettings: "Slack settings",
      orgTeamsSettings: "Microsoft Teams settings",
      orgProvisioningSettings: "Provisioning settings",
      orgCscSettings: "Signing provider settings",
      signingCredentials: "Signing credential",
      signingRequests: "Signing request",
      presentationTransaction: "Presentation request",
      outboundPresentationRequest: "Credential request",
      verificationTemplate: "Check template",
      verificationSession: "Check",
      presentationRequestTemplate: "Credential request template",
      orgIdentityProofingSettings: "Identity proofing settings",
      identityProofingFlow: "Identity proofing flow",
      identityProofingBrand: "Identity proofing brand",
      identityProofingRequest: "Identity proofing request",
      identityProofingCustomer: "Identity proofing customer",
    },
    actions: {
      attestationHeldReceived: "Received a credential",
      attestationHeldStatusChanged: "Credential status changed at the issuer",
      orgCreated: "Created organization",
      orgUpdated: "Updated organization",
      orgDeleted: "Deleted organization",
      exportRequested: "Exported organization data",
      orgTestModeChanged: "Changed test mode",
      memberInvited: "Invited member",
      inviteResent: "Resent invitation",
      inviteRevoked: "Revoked invitation",
      inviteUpdated: "Updated invitation",
      inviteAccepted: "Accepted invitation",
      acceptRejected: "Rejected accept attempt",
      inviteDeclined: "Declined invitation",
      memberRevoked: "Revoked membership",
      roleChanged: "Changed role",
      inviteExpired: "Invitation expired",
      memberTypeChanged: "Changed member type",
      reviewRightChanged: "Changed reviewer right",
      identityRequested: "Requested identification",
      identityReverified: "Re-confirmed identity",
      identityReverifyRejected: "Rejected re-identification attempt",
      identityReminderSent: "Sent identity reminder",
      identityOverdue: "Identity confirmation overdue",
      identitySettingsUpdated: "Updated re-identification settings",
      vogRequested: "Requested VOG",
      vogChecked: "VOG passed",
      vogRejected: "VOG rejected",
      vogMismatch: "VOG identity mismatch",
      vogInsufficientScope: "VOG missing required codes",
      vogReminderSent: "Sent VOG reminder",
      vogExpired: "VOG expired",
      screeningSettingsUpdated: "Updated VOG screening settings",
      mandateGranted: "Granted mandate",
      mandateRevoked: "Revoked mandate",
      deptCreated: "Created department",
      deptUpdated: "Updated department",
      deptDeleted: "Deleted department",
      identityChanged: "Identity changed",
      identityReviewRequired: "Identity review required",
      identityReviewApproved: "Approved identity review",
      identityReviewRejected: "Rejected identity review",
      userPurged: "User purged",
      qerdsMessageSent: "Sent secure message",
      qerdsMessageReceived: "Received secure message",
      qerdsMessageRead: "Opened secure message",
      qerdsAddressProvisioned: "Provisioned digital address",
      qerdsAddressDefaultChanged: "Changed default address",
      qerdsAddressDeleted: "Deleted digital address",
      qerdsContactAdded: "Added contact",
      qerdsContactDeleted: "Deleted contact",
      postguardKeySet: "Set PostGuard API key",
      postguardKeyRemoved: "Removed PostGuard API key",
      postguardEncryptionKeySet: "Set PostGuard encryption key",
      postguardEncryptionKeyRemoved: "Removed PostGuard encryption key",
      postguardFileSent: "Sent encrypted file",
      postguardNotificationDeliverySet: "Set recipient notifications",
      walletOpened: "Opened wallet",
      walletBootstrapped: "Bootstrapped wallet",
      walletSuspended: "Suspended wallet",
      walletResumed: "Resumed wallet",
      walletRevoked: "Revoked wallet",
      representationClaimed: "Claimed representation",
      representationRevoked: "Revoked representation",
      walletUnitActivated: "Activated wallet unit",
      walletUnitRevoked: "Revoked wallet unit",
      wscaAccountActivated: "Activated the holder wallet",
      wscaAccountRotated: "Rotated the wallet secret",
      kvkRegistrationValidated: "KVK validated registration",
      kvkRegistrationNotValidated: "KVK rejected registration",
      kvkRegistrationDeclared:
        "Company registered as stated, not checked at KVK",
      attestationSchemaCreated: "Created attestation schema",
      attestationSchemaUpdated: "Updated attestation schema",
      attestationSchemaDeleted: "Deleted attestation schema",
      attestationTemplateCreated: "Created attestation template",
      attestationTemplateUpdated: "Updated attestation template",
      attestationTemplateDeleted: "Deleted attestation template",
      attestationIssued: "Issued attestation",
      attestationClaimed: "Claimed attestation",
      attestationRevoked: "Revoked attestation",
      attestationOfferCancelled: "Cancelled attestation offer",
      attestationDeclined: "Recipient declined an attestation offer",
      attestationKeyAdded: "Added attestation key",
      attestationKeySuspended: "Suspended attestation key",
      attestationKeyRevoked: "Revoked attestation key",
      attestationHeldDeleted: "Removed a received credential",
      attestationOfferAccepted: "Accepted an incoming credential offer",
      attestationOfferDeclined: "Declined an incoming credential offer",
      attestationOfferFailed:
        "An incoming credential offer could no longer be accepted",
      emailSettingsUpdated: "Updated email settings",
      emailTemplateUpdated: "Updated mail template",
      emailTemplateReset: "Reverted mail template to the default",
      issuerSettingsUpdated: "Updated issuer settings",
      themeSettingsUpdated: "Updated theme settings",
      onboardingSettingsUpdated: "Updated onboarding attestations",
      notificationSettingsUpdated: "Updated notification settings",
      slackSettingsUpdated: "Updated Slack settings",
      teamsSettingsUpdated: "Updated Microsoft Teams settings",
      provisioningSettingsUpdated: "Updated provisioning settings",
      cscSettingsUpdated: "Updated signing provider settings",
      signingCredentialLinked: "Linked a signing credential",
      signingRequested: "Requested a document signature",
      signingSigned: "Signed a document",
      signingCompleted: "Completed a document signature",
      signingDelivered: "Delivered a signed document",
      signingFailed: "Document signature failed",
      signingDeclined: "Declined a document signature",
      presentationRequested: "Received a presentation request",
      presentationOrgSelected: "Selected the organization for a presentation",
      presentationCompleted: "Sent a presentation",
      presentationDenied: "Declined a presentation request",
      presentationExpired: "Presentation request expired",
      presentationRequestReceived: "Received a presentation request over QERDS",
      presentationRequestSent: "Requested credentials from an organization",
      presentationRequestTemplateCreated: "Saved a credential request template",
      presentationRequestTemplateDeleted:
        "Deleted a credential request template",
      presentationResponseReceived:
        "Received an answer to a credential request",
      presentationRequestFailed: "Credential request failed",
      verificationTemplateCreated: "Created check template",
      verificationTemplateDeleted: "Deleted check template",
      verificationStarted: "Started a check",
      verificationCompleted: "Completed a check",
      identityProofingFlowCreated: "Created identity proofing flow",
      identityProofingFlowsConfigured:
        "Changed the identity proofing flows available to members",
      identityProofingFlowVersionCreated:
        "Saved a new version of an identity proofing flow",
      identityProofingFlowVersionActivated:
        "Activated a version of an identity proofing flow",
      identityProofingRequested: "Sent identity proofing request",
      identityProofingSessionCreated: "Created identity proofing session",
      identityProofingSessionStarted: "Started identity proofing",
      identityProofingSessionHandover: "Issued a new identity proofing code",
      identityProofingDocumentScanStarted: "Started the document scan",
      identityProofingDocumentScanFailed: "Document scan out of attempts",
      identityProofingSessionEnded:
        "Identity proofing session ended unfinished",
      identityProofingSessionCancelled: "Identity proofing session cancelled",
      identityProofingSessionPurged: "Identity proofing session erased",
      identityProofingResultRead: "Read identity proofing result",
      identityProofingDeviceClaimed: "Device claimed identity proofing session",
      identityProofingDeviceHandedOver:
        "Identity proofing session handed over to another device",
      identityProofingHandoverIssued: "Handover to another device offered",
      identityProofingHandoverClaimFailed: "Handover to another device refused",
      identityProofingAccessDenied:
        "Device refused access to identity proofing session",
      identityProofingApproved: "Identity verified",
      identityProofingRejected: "Identity verification rejected",
      identityProofingNeedsReview: "Identity verification needs review",
      identityProofingReviewDecided: "Identity verification review decided",
      identityProofingDataExported: "Data request data downloaded",
      identityProofingFlowKindConfigured: "Identity proofing flow type set",
      identityProofingCustomerCreated: "Added identity proofing customer",
      identityProofingCustomerUpdated: "Updated identity proofing customer",
      identityProofingCustomerFlowsConfigured:
        "Changed the identity proofing flows assigned to a customer",
      identityProofingCustomerRemoved: "Removed identity proofing customer",
      identityProofingSettingsUpdated: "Updated identity proofing settings",
      identityProofingApiKeyCreated: "Created API token",
      identityProofingApiKeyRevoked: "Revoked API token",
      identityProofingApiKeyRevealed: "Showed API token",
      identityProofingWebhookConfigured: "Configured webhook endpoint",
      identityProofingWebhookSecretRotated: "Rotated webhook secret",
      identityProofingWebhookRemoved: "Removed webhook endpoint",
      identityProofingPaused: "Paused identity proofing",
      identityProofingFlowHostedConfigured: "Changed a flow's hosted page",
      identityProofingFlowBrandingConfigured: "Changed a flow's branding",
      identityProofingFlowBrandConfigured: "Changed a flow's brand",
      identityProofingBrandCreated: "Added a brand",
      identityProofingBrandUpdated: "Changed a brand",
      identityProofingBrandRemoved: "Removed a brand",
      identityProofingFlowDiplomasConfigured:
        "Changed whether a flow asks for diplomas",
      identityProofingDiplomaAdded: "Added a diploma",
      identityProofingDiplomaRejected: "Refused a diploma",
      identityProofingFlowAddressConfigured:
        "Changed whether a flow asks for the address",
      identityProofingAddressAdded: "Entered an address",
      identityProofingAddressReviewed: "Reviewed an address",
      identityProofingReviewItemDecided: "Decided a review",
      identityProofingReviewLinkCreated: "Made a review link",
      identityProofingFlowEmploymentConfigured:
        "Changed whether a flow asks for the Verzekeringsbericht",
      identityProofingEmploymentAdded: "Added a Verzekeringsbericht",
      identityProofingEmploymentRejected: "Refused a Verzekeringsbericht",
      identityProofingDocumentUnchecked:
        "Kept a document whose seal could not be checked",
      identityProofingResumed: "Resumed identity proofing",
      provisioningRunCompleted: "Synced users from the directory",
      provisioningRunFailed: "Directory sync failed",
    },
  },
  memberInvite: {
    title: "Invite member",
    subtitle:
      "Send a Yivi onboarding link. The member binds their personal Yivi wallet to the organization.",
    send: "Send invitation",
    sending: "Sending…",
    alreadyMember: "That person is already a member of this organization.",
    alreadyInvited:
      "That person has already been invited to this organization.",
    error: "Could not invite member: {{message}}",
    givenNamesRequired: "Enter the member's first names.",
    lastNameRequired: "Enter the member's last name.",
    emailRequired: "Enter an e-mail address.",
    emailInvalid: "Enter a valid e-mail address.",
    howTo: "How to invite",
    modes: {
      email: "E-mail",
      link: "Shareable link",
      bulk: "Bulk CSV",
    },
    recipient: "Recipient",
    groupContact: "Contact",
    groupRoleDept: "Role & department",
    givenNames: "First names",
    lastName: "Last name",
    email: "E-mail address",
    selectDepartment: "Select department",
    roleMember: "Member",
    roleAdmin: "Admin",
    memberType: "Member type",
    memberTypeEmployee: "Employee",
    memberTypeExternal: "External",
    memberTypeHint:
      "Externals (contractors, temp and partner staff) can be held to a shorter re-identification interval than employees.",
    externalOrganisation: "Works for",
    externalOrganisationPlaceholder: "e.g. Contractors BV",
    attestations: "Attestations to auto-issue on onboarding",
    attestationsHint:
      "Applies to every new member of this organization, not just this invitation.",
    attestationsEmpty: "No attestations are auto-issued yet.",
    attestationsNoTemplates:
      "Create a natural-person attestation template to auto-issue one.",
    addMore: "Add more",
    removeAttestation: "Remove {{name}}",
    preview: {
      open: "Preview e-mail",
      title: "Welcome to {{org}} on Yivi",
      greeting: "Hi there,",
      body: "You've been invited to {{org}}. Open the link below on your phone with Yivi installed to bind your wallet.",
      expiry: "This invitation expires in 7 days.",
    },
    appNote:
      "The member needs the personal Yivi app installed to accept. Their BSN and other personal data stay on their phone.",
  },
  memberDetail: {
    title: "Member",
    notFound: "This member could not be found.",
    issue: "Issue attestation",
    attestations: "Issued attestations",
    attestationsPlaceholder: "Attestation issuance is coming soon.",
    timeline: {
      title: "Activity timeline",
      empty: "No activity has been recorded for this member yet.",
      error: "Could not load this member's activity: {{message}}",
      by: "by {{actor}}",
      loadMore: "Load more",
    },
    active: "Active member",
    identifiedOn: "Identified on",
    never: "Never",
    identityDueOn: "Re-identify before",
    memberType: "Member type",
    externalOrganisation: "Works for",
    requestIdentification: "Request identification",
    requestIdentificationHint:
      "Asks this member to re-confirm their identity now. They get an e-mail with a link.",
    identityRequested: "Identification requested",
    vogValidUntil: "VOG valid until",
    vogNone: "No VOG on file",
    requestVog: "Request VOG",
    requestVogHint:
      "Asks this member to submit a VOG now. They get an e-mail with a link to submit it, no sign-in needed.",
    vogRequested: "VOG requested",
    uploadVog: "Upload VOG on behalf of member",
    uploadVogHint:
      "Uploads and validates a VOG PDF the same way the member's own upload does; matched against their identity on file.",
    uploadVogError: "Could not check this VOG: {{message}}",
    vogHistory: {
      title: "VOG history",
      empty: "No VOG has been checked for this member yet.",
      error: "Could not load VOG history: {{message}}",
      columns: {
        checkedAt: "Checked",
        method: "Method",
        result: "Result",
        validUntil: "Valid until",
      },
      methodPdf: "PDF upload",
      methodCredential: "pbdf.vog credential",
      resultMismatch: "Identity mismatch",
      resultInsufficientScope: "Missing required codes",
    },
    sendMessage: "Send message",
    offboard: "Off-board member",
    offboardConfirm: {
      title: "Off-board member",
      body: "Remove {{name}} from this organization? They lose access immediately. This does not delete their account.",
      lastAdmin:
        "This is the organization's only admin. Promote another member to admin first.",
      error: "Could not off-board this member: {{message}}",
      confirm: "Off-board",
    },
  },
  memberEdit: {
    title: "Edit member",
    jobTitlePlaceholder: "e.g. Engineering Lead",
    noDepartment: "No department",
    memberType: "Member type",
    memberTypeEmployee: "Employee",
    memberTypeExternal: "External",
    memberTypeHint:
      "Externals can be held to a shorter re-identification interval than employees.",
    externalOrganisation: "Works for",
    externalOrganisationPlaceholder: "e.g. Contractors BV",
    canReviewHint:
      "Decides identity checks and data requests under Reviews. Admins always can.",
    lastAdmin:
      "This is the organization's only admin. Promote another member to admin first.",
  },
  signing: {
    title: "Sign documents",
    subtitle: "Electronic signatures via your organization's signing provider",
    credentialTitle: "Signing credential",
    credentialDescription:
      "Your signing certificate is fetched once and reused for each signature. To link it, you identify with your wallet app.",
    credentialIdLabel: "Credential ID",
    keyAlgoLabel: "Key algorithm",
    notLinked: "No signing credential is linked yet.",
    linkButton: "Link signing credential",
    relinkButton: "Re-link credential",
    linkedToast: "Signing credential linked.",
    linkFailedToast: "Linking the signing credential was not completed.",
    credentialLoadError: "Could not load your signing credential.",
    walletHint:
      "You will be redirected to the signing provider to identify with your wallet app, then returned here.",
    signTitle: "Sign a document",
    signDescription:
      "Upload a PDF. Its hash is authorized with your wallet, signed by the provider, and the signed PDF is returned to you.",
    signNeedsCredential: "Link a signing credential first.",
    signButton: "Sign document",
    reviewButton: "Review and sign",
    viewer: {
      label: "Document {{filename}}",
      loading: "Loading the document…",
      error:
        "The document could not be shown. Reload the page to try again before you sign.",
      page: "Page {{page}} of {{total}}",
      previous: "Previous page",
      next: "Next page",
    },
    requestTitle: "Signing request",
    requestPending:
      "Waiting for you to authorize the signature in your wallet…",
    requestCompleted: "{{filename}} was signed.",
    requestFailed: "Signing failed: {{reason}}",
    requestFailedGeneric: "the request did not complete",
    requestDeclined: "{{name}} declined to sign this document.",
    requestDeclinedReason: "Reason: {{reason}}",
    requestLoadError: "Could not load the signing request.",
    downloadButton: "Download signed PDF",
    downloadedToast: "Signed document downloaded.",
    downloadError: "Could not download the signed document.",
    notConfigured: "Configure a CSC signing provider in settings first.",
    noCredentialError: "Link a signing credential before signing.",
    startError: "Could not start signing: {{message}}",
    tabToSign: "To sign",
    tabNew: "New request",
    tabCredential: "My credential",
    tabHistory: "History",
    newTitle: "New signing request",
    newDescription:
      "Upload a PDF, choose who must sign it, and where the signed document should be delivered.",
    documentLabel: "Document (PDF)",
    documentChoose: "Choose file",
    documentReplace: "Replace file",
    documentRemove: "Remove",
    documentNone: "No file chosen",
    documentTooLarge: "The document is larger than {{size}}.",
    signersLabel: "Signers",
    signersHint:
      "Add everyone who must sign, in the order you want them to sign. A member signs from their own account; an external signee gets a link by email and signs with their own wallet.",
    signersEmpty: "No signers added yet.",
    addSignerLabel: "Add a signer",
    addSigner: "Add",
    removeSigner: "Remove {{name}}",
    externalTag: "external",
    externalHint:
      "The signee receives a one-time link by email. They do not need an account.",
    externalNamePlaceholder: "Name (optional)",
    externalEmailPlaceholder: "signee@example.org",
    searchMembers: "Search members…",
    noMembers: "No members found.",
    orderLabel: "Signing order",
    parallelHint: "Signers may sign in any order.",
    sequentialHint: "Signers sign one after another, in the order selected.",
    recipientLabel: "Deliver to",
    recipientEmailPlaceholder: "recipient@example.org",
    recipientQerdsPlaceholder: "QERDS address",
    recipientNamePlaceholder: "Recipient name (optional)",
    messagePlaceholder: "Message to the recipient (optional)",
    messageSignersPlaceholder: "Message to the signees (optional)",
    createdToast: "Signing request created.",
    documentStepHint: "Upload the PDF that everyone will sign.",
    documentMeta_one: "{{count}} signee",
    documentMeta_other: "{{count}} signees",
    wizardBack: "Back",
    wizardNext: "Continue",
    sendRequest: "Send request",
    steps: {
      document: "Document",
      signees: "Signees",
      placement: "Placement",
      delivery: "Delivery",
    },
    deliveryTitle: "Where should the signed document go?",
    deliveryStepHint:
      "This happens once everyone has signed. You can always download it from History.",
    deliveryNoneDesc: "Nothing is sent. Pick it up from History.",
    deliverySignersDesc: "Everyone who signed gets the PDF by email.",
    deliveryEmailDesc: "Plain attachment to the recipient.",
    deliveryQerdsDesc: "Registered delivery to the named recipient.",
    summaryTitle: "Ready to send",
    summaryMarksLabel: "Marks placed",
    summaryOrderLabel: "Order",
    summaryDeliveryLabel: "Delivery",
    noVisibleMarkWarning: "{{name}} signs without a visible mark.",
    placement: {
      railTitle: "Where does each signee sign?",
      railHint:
        "Pick a signee, choose signature or initials, then click the page. A signee without a mark still signs, just without a visible block.",
      applyInitials: "Apply initials to",
      thisPageOnly: "This page only",
      everyPageCount: "Every page ({{count}})",
      noMark: "No mark",
      onThisPage_one: "{{count}} mark on this page",
      onThisPage_other: "{{count}} marks on this page",
      clickToPlace:
        "Click the page to drop a mark for {{name}}. Drag to move, or select and use the arrow keys.",
      signerLegend: "Placing for",
      markCount_one: "{{count}} mark",
      markCount_other: "{{count}} marks",
      kindSignature: "Signature block",
      kindParaph: "Initials",
      firstPage: "First page",
      previousPage: "Previous page",
      nextPage: "Next page",
      lastPage: "Last page",
      pageOf: "Page {{page}} of {{count}}",
      placeOnPage: "Place in the middle of this page",
      widthLabel: "Width (pt)",
      heightLabel: "Height (pt)",
      removeMark: "Remove from this page",
      removeParaphs: "Remove all initials",
      markLabel:
        "{{kind}} for {{name}} on page {{page}}, at {{x}} by {{y}} points. Use the arrow keys to move it.",
      keyboardHint:
        "Drag a mark to move it, or select it and use the arrow keys. Hold Shift for larger steps.",
      loadError: "Could not open this PDF for placement.",
      incomplete:
        "Give every signer a signature block, or remove all placements to sign without visible marks.",
    },
    toSignEmpty: "No documents are waiting for your signature.",
    toSignError: "Could not load documents awaiting your signature.",
    requestedBy: "Requested by {{name}}",
    requestedViaApi: "Requested through the API",
    alreadySigned: "You have already signed this document.",
    notYourTurn: "An earlier signer must sign first.",
    signInProgress: "Another signature is in progress; try again shortly.",
    modeLabel: {
      parallel: "Any order",
      sequential: "In sequence",
    },
    channel: {
      none: "Do not send (download only)",
      signers: "Email the signees",
      email: "Email someone else",
      qerds: "QERDS (registered delivery)",
    },
    signerStatus: {
      pending: "Pending",
      signed: "Signed",
      failed: "Failed",
      declined: "Declined",
    },
    signerKind: {
      internal: "Organization member",
      external: "External signee",
    },
    requestStatus: {
      awaitingSignatures: "Awaiting signatures",
      completed: "Completed",
      failed: "Failed",
      declined: "Declined",
    },
    decline: {
      button: "Decline",
      dialogTitle: "Decline to sign",
      dialogHint:
        "The requester will be told you declined. This cannot be undone.",
      reasonLabel: "Reason (optional)",
      reasonPlaceholder: "Let the requester know why (optional)",
      confirm: "Decline document",
      toastSuccess: "You declined to sign this document.",
      toastError: "Could not decline. Try again.",
    },
    deliveryStatus: {
      notRequested: "No delivery",
      pending: "Delivering…",
      delivered: "Delivered",
      failed: "Delivery failed",
    },
    external: {
      askedBy: "{{org}} asks you to sign this document",
      youLabel: "Signing as",
      progressLabel: "Signatures",
      progress: "{{signed}} of {{total}}",
      reviewDocument: "Open in a new tab",
      needsCredential:
        "Link your signing certificate first. You identify with your wallet app once; after that you can sign.",
      linkButton: "Link signing certificate",
      signButton: "Sign document",
      declineButton: "Decline",
      notYourTurn:
        "An earlier signer must sign first. Come back to this link later.",
      linkedToast: "Signing certificate linked.",
      linkFailedToast: "Linking the signing certificate was not completed.",
      startError: "Could not start. Try again.",
      declineError: "Could not decline. Try again.",
      attemptFailed:
        "Your last attempt did not complete. You can try signing again.",
      signedTitle: "You signed this document",
      signedAllHint: "Everyone has signed. The document is complete.",
      signedWaitingHint: "The other signers still have to sign.",
      declinedTitle: "You declined to sign",
      declinedHint: "The requester has been notified.",
      requestDeclinedTitle: "This request was declined",
      requestDeclinedHint: "Another signer declined to sign this document.",
      failedTitle: "This request did not complete",
      failedHint: "Contact the organization that asked you to sign.",
      invalidTitle: "This link is no longer valid",
      invalidHint:
        "The link has expired or has already been used. Ask the organization for a new one.",
      errorTitle: "Something went wrong",
      errorHint: "Could not load this signing request. Try again later.",
      walletHint:
        "You will be sent to the signing provider to identify with your wallet app, then returned here.",
      returnTo: "Return to {{host}}",
    },
    authorize: {
      link: {
        title: "Identify yourself to get your signing certificate",
        choose:
          "In the Yivi app you choose what to share: your passport, identity card or residence permit, or your registered personal data (BRP).",
        name: "The name you share is the name on your signature.",
      },
      sign: {
        title: "Approve signing {{document}}",
        titleUnnamed: "Approve signing this document",
        intro: "Approve this signature in the Yivi app.",
        sourceMrtd:
          "Share your passport, identity card or residence permit. It has to be the same one your signing certificate was issued with.",
        sourceBrp:
          "Share your registered personal data (BRP). It has to be the same data your signing certificate was issued with.",
      },
      scanHint:
        "Scan the QR code with the Yivi app, or open the app on this device.",
      openYivi: "Open the Yivi app",
      cancelError: "Could not cancel. Try again.",
      leaving: "Taking you back…",
      finishing: "Approved. Finishing up…",
      dialogTitle: "Approve in the Yivi app",
      denied: {
        title: "Not approved",
        identityMismatch:
          "The identity you shared is not the one your signing certificate was issued to.",
        identityIncomplete:
          "What you shared carried no name or date of birth, so it cannot be used to sign.",
        generic: "This was not approved.",
        continue: "Continue",
      },
      expired: {
        title: "This authorization has expired",
        message: "Start again from the signing page.",
      },
      error: {
        title: "Something went wrong",
        message: "Could not load this authorization. Try again later.",
      },
    },
  },
  signedDocuments: {
    title: "Signed documents",
    subtitle: "History of co-signing requests and their delivery",
    adminOnly: "Only administrators can view the signed-documents history.",
    loadError: "Could not load the signed documents: {{message}}",
    empty: "No signing requests yet.",
    loadMore: "Load more",
    download: "Download",
    columns: {
      created: "Created",
      document: "Document",
      signers: "Signers",
      recipient: "Recipient",
      status: "Status",
    },
  },
  settings: {
    title: "Settings",
    subtitle: "Organisation profile and preferences",
    tabOrg: "Organisation",
    tabMandates: "Mandates",
    tabIdentity: "Identity",
    tabScreening: "Screening (VOG)",
    tabBranding: "Branding",
    tabPrivacy: "Data and privacy",
    dataExport: {
      title: "Download all data",
      intro:
        "One ZIP file with everything this organisation holds in the wallet: the organisation and its members, credentials, messages with their evidence, signed documents, identity checks whose data is still kept, settings and the audit log. Passwords, keys and data that was already deleted are left out.",
      audit:
        "The download is recorded in the audit log. Other admins can get an e-mail about it under Communication › Notifications.",
      button: "Download ZIP",
      error: "The download failed. Try again.",
    },
    tabCommunication: "Communication",
    tabEmail: "E-mail",
    tabMailTemplates: "Mail templates",
    tabSlack: "Slack",
    tabTeams: "Microsoft Teams",
    tabNotifications: "Notifications",
    tabIssuer: "Issuer",
    tabProvisioning: "Directory sync",
    tabSigning: "Signing",
    tabPostguard: "PostGuard",
    tabWallets: "Wallets",
    brandingWallet: "Look",
    brandingWalletHint:
      "One look for the business wallet, the proofing mail, the hosted page and the Idem app.",
    brandingExternal: "Name and contact",
    brandingExternalHint:
      "What the proofing mail, the hosted page and the Idem app say to a person outside the organisation.",
    unsaved: {
      title: "Leave without saving?",
      message: "Your changes to the branding are not saved.",
      leave: "Leave",
    },
    adminOnly: "Only organisation admins can manage settings.",
    discard: "Discard",
    organisation: {
      title: "Organisation",
      editName: "Edit name",
      name: "Name",
      shortName: "Short name",
      wallet: {
        title: "Business wallet",
        hint: "From your registration; contact support to change these.",
        kvkNumber: "KVK number",
        euid: "EUID",
        address: "Digital address",
        noAddress: "No default digital address",
        status: "Status",
      },
      statuses: {
        active: "Active",
        suspended: "Suspended",
        revoked: "Revoked",
      },
      internalId: "Internal ID, for support:",
    },
  },
  notifications: {
    heading: "Event notifications",
    description:
      "Choose which events your organization is notified about, and on which channel. Only admins are notified; delivery uses the organization's e-mail and Slack settings.",
    eventColumn: "Event",
    groups: {
      membership: "Members",
      wallet: "Wallet",
      qerds: "Secure messaging",
      postguard: "PostGuard",
      attestation: "Attestations",
      signing: "Document signing",
    },
    channels: {
      email: "E-mail",
      slack: "Slack",
      msteams: "Microsoft Teams",
    },
    slackNotConfigured:
      "Slack is not configured yet, so Slack notifications won't be delivered until you set it up.",
    configureSlack: "Configure Slack",
    teamsNotConfigured:
      "Microsoft Teams is not configured yet, so Teams notifications won't be delivered until you set it up.",
    configureTeams: "Configure Microsoft Teams",
    loadError: "Could not load notification settings: {{message}}",
    saveError: "Could not save notification settings: {{message}}",
  },
  identitySettings: {
    heading: "Re-identification",
    description:
      "Members prove their identity with a passport, ID card or residence permit when they join. Set how often they have to prove it again, and what happens when they do not.",
    intervals: "How often",
    employeeInterval: "Employees",
    externalInterval: "Externals",
    intervalHint:
      "Counted from the last time the member proved their identity. Externals are usually re-checked more often than employees.",
    intervalOff: "Never",
    intervalMonths_one: "Every month",
    intervalMonths_other: "Every {{count}} months",
    reminders: "Reminders",
    reminderDaysBefore: "Remind before the deadline",
    reminderDaysBeforePlaceholder: "e.g. 30, 14, 7",
    reminderDaysBeforeHint:
      "Days before the deadline, separated by commas. The largest value is also when a member starts showing as due soon.",
    overdueReminderIntervalDays: "Repeat every",
    overdueReminderIntervalDaysHint:
      "How many days between reminders once a member is overdue.",
    overdueReminderMaxCount: "At most",
    overdueReminderMaxCountHint:
      "The total number of reminders one deadline may produce, so nobody is mailed forever.",
    days_one: "{{count}} day",
    days_other: "{{count}} days",
    reminders_one: "{{count}} reminder",
    reminders_other: "{{count}} reminders",
    credential: "Credential freshness",
    credentialMaxAgeDays: "Accept a credential obtained at most",
    credentialMaxAgeOff: "Any age",
    credentialMaxAgeHint:
      "Refuses a re-identification whose passport, ID-card or residence-permit credential was obtained from its issuer longer ago than this. The member has to get a fresh one in their wallet first. Off by default.",
    consequence: "When a member is overdue",
    consequenceFlag: "Flag only",
    consequenceFlagHint:
      "Shows the status in the member list and detail, sends the reminders, and changes nothing else.",
    consequenceBlock: "Flag and block",
    consequenceBlockHint:
      "Also refuses to issue credentials to the member and refuses them as a document signer until they re-identify. Read access and existing sessions are untouched.",
    save: "Save settings",
    saveError: "Could not save re-identification settings: {{message}}",
    loadError: "Could not load re-identification settings: {{message}}",
    reminderDaysInvalid:
      "Enter reminder days as whole numbers above zero, separated by commas.",
    unconfigured:
      "Re-identification is off for this organization: no deadlines are computed and no reminders are sent until you save an interval.",
    recomputeNote:
      "Saving recomputes every member's deadline from when they last proved their identity.",
  },
  screeningSettings: {
    heading: "Member screening (VOG)",
    description:
      "Members prove they hold a valid certificate of conduct (VOG) by uploading it, checked live against validatie.nl, or by disclosing the pbdf.vog credential once you opt in. The organization keeps only the outcome, never the document.",
    requiredFor: "Required for",
    requiredForNobody: "Nobody",
    requiredForEmployees: "Employees",
    requiredForExternals: "Externals",
    requiredForBoth: "Employees and externals",
    requiredCodes: "Required function aspects",
    requiredCodesHint:
      "A member's VOG must cover every code selected here. Codes are Justis' own numbering; a value your sector requires but that is not listed can be added below.",
    aspectCode: "Aspect {{code}}",
    extraCodes: "Other required codes",
    extraCodesPlaceholder: "e.g. 43, 91",
    extraCodesHint:
      "Two-digit specific-profile numbers, separated by commas, in addition to the function aspects above.",
    extraCodesInvalid: "Enter two-digit codes separated by commas.",
    maxAge: "Maximum age at upload",
    maxAgeOff: "Any age",
    maxAgeHint:
      "Refuses a VOG whose issue date is older than this. Off by default.",
    recheck: "Re-check interval",
    employeeInterval: "Employees",
    externalInterval: "Externals",
    intervalOff: "Never",
    intervalMonths_one: "Every month",
    intervalMonths_other: "Every {{count}} months",
    recheckAnchor: "Count the interval from",
    recheckAnchorIssueDate: "The VOG's issue date",
    recheckAnchorCheckedAt: "The date it was checked",
    reminders: "Reminders",
    reminderDaysBefore: "Remind before expiry",
    reminderDaysBeforePlaceholder: "e.g. 30, 14, 7",
    reminderDaysBeforeHint:
      "Days before expiry, separated by commas. The largest value is also when a member starts showing as expiring.",
    overdueReminderIntervalDays: "Repeat every",
    overdueReminderIntervalDaysHint:
      "How many days between reminders once a member's VOG has expired.",
    overdueReminderMaxCount: "At most",
    overdueReminderMaxCountHint:
      "The total number of reminders one expiry may produce, so nobody is mailed forever.",
    days_one: "{{count}} day",
    days_other: "{{count}} days",
    reminders_one: "{{count}} reminder",
    reminders_other: "{{count}} reminders",
    consequence: "When a member's VOG is overdue",
    consequenceFlag: "Flag only",
    consequenceFlagHint:
      "Shows the status in the member list and detail, and sends the reminders.",
    consequenceBlock: "Flag and block",
    consequenceBlockHint:
      "Reserved for a future release; behaves as flag only today.",
    credential: "pbdf.vog credential",
    acceptCredential: "Accept the pbdf.vog credential",
    acceptCredentialHint:
      "This credential is issued by Stichting Privacy by Design about a VOG it validated at the time of issuance - it is not a live statement from Justis, and Justis cannot revoke it. Accept this trade-off only if that is acceptable for your use case; the always-on PDF upload validates against Justis directly.",
    save: "Save settings",
    saveError: "Could not save screening settings: {{message}}",
    loadError: "Could not load screening settings: {{message}}",
    unconfigured:
      "Screening is off for this organization: no member is asked for a VOG until you save a policy.",
    recomputeNote:
      "Saving recomputes every member's VOG expiry under the new re-check interval.",
  },
  provisioningSettings: {
    heading: "Microsoft Entra ID",
    description:
      "Sync your members and departments in from your Microsoft Entra directory. Provisioned people are invited: they still prove their identity with their wallet before their membership is active.",
    source: "Source",
    tenantId: "Directory (tenant) ID",
    tenantIdPlaceholder: "e.g. 00000000-0000-0000-0000-000000000000",
    clientId: "Application (client) ID",
    clientIdPlaceholder: "e.g. 11111111-1111-1111-1111-111111111111",
    clientSecret: "Client secret",
    secretPlaceholder: "Client secret value",
    secretUnchanged: "Leave blank to keep the stored secret",
    groupId: "Group ID",
    groupIdPlaceholder: "e.g. 22222222-2222-2222-2222-222222222222",
    groupIdHint:
      "Only members of this group are synced. Leave blank to sync the whole directory.",
    adminGroupIds: "Admin group IDs",
    adminGroupIdsPlaceholder: "One group ID per line",
    adminGroupIdsHint:
      "Members of these groups become organization admins. One group ID per line.",
    enabled: "Enable directory sync",
    enabledHint:
      "When enabled, the directory is synced automatically on a schedule.",
    credentialsRequired:
      "Enter the tenant ID and application (client) ID before enabling sync.",
    secretRequired: "Enter a client secret before enabling sync.",
    saveError: "Could not save directory sync settings: {{message}}",
    saveErrors: {
      no_encryption_key:
        "This deployment cannot store a client secret because no directory encryption key is configured. Ask the server administrator to set PROVISIONING_ENCRYPTION_KEY.",
    },
    loadError: "Could not load directory sync settings: {{message}}",
    syncHeading: "Sync now",
    syncDescription:
      "Run a sync immediately using the saved configuration. This may take a few minutes for a large directory.",
    syncNow: "Sync now",
    syncDisabled: "Save an enabled configuration before running a sync.",
    lastRun: "Last run:",
    lastRunError: "Last error: {{message}}",
    runStatus: {
      succeeded: "Succeeded",
      failed: "Failed",
    },
    resultSummary:
      "{{invited}} invited, {{updated}} updated, {{removed}} removed, {{departments}} departments created.",
    skipCount_one: "{{count}} skipped ({{reason}})",
    skipCount_other: "{{count}} skipped ({{reason}})",
    skipReasons: {
      incomplete: "missing name or e-mail",
      conflict: "e-mail already in use",
      last_admin: "would remove the last admin",
      removed_locally: "removed here",
    },
    syncError: "The sync failed: {{message}}",
    syncErrors: {
      not_configured: "Directory sync is not configured for this organization.",
      disabled: "Directory sync is disabled. Enable it and save first.",
      unknown_source: "This deployment has no driver for the selected source.",
      incomplete_config:
        "The configuration is incomplete. Check the tenant ID, client ID and secret.",
      empty_directory:
        "The source returned no accounts, so nothing was changed. Check the credential, group ID and permissions.",
      sync_timeout: "The sync did not finish in time. Try again.",
      sync_failed:
        "Could not reach the directory. Check the credential and permissions, then see the last error above.",
    },
    setup: {
      heading: "Setting up the Entra app registration",
      intro:
        "Create an app registration in Microsoft Entra ID and grant it read access to your directory, then paste its details above.",
      steps: [
        "In the Microsoft Entra admin center, register a new application (single tenant).",
        "Under API permissions, add the Microsoft Graph application permissions User.Read.All and GroupMember.Read.All.",
        "Grant admin consent for those permissions.",
        "Under Certificates & secrets, create a client secret and copy its value.",
        "Copy the directory (tenant) ID and application (client) ID from the app's Overview, then paste all three above.",
      ],
    },
  },
  issuerSettings: {
    title: "Issuer instance",
    intro:
      "This organization issues attestations from its own Veramo issuer instance. The instance name is the path segment offers route to; the display name and logo are the issuer's branding shown in wallets.",
    instanceName: "Instance name",
    displayName: "Display name",
    logo: "Logo",
    logoChoose: "Choose file",
    logoRemove: "Remove",
    logoHint: "PNG, JPEG, GIF, WebP or SVG, up to 512 KB.",
    logoTypeInvalid: "The logo must be a PNG, JPEG, GIF, WebP or SVG image.",
    logoTooLarge: "The logo must be 512 KB or smaller.",
    logoPreviewAlt: "Logo preview",
    enabled: "Enabled",
    enabledHint: "Route this organization's offers to its own instance",
    instanceNameInvalid:
      "Instance name must be a lowercase slug (a–z, 0–9, hyphen).",
    loadError: "Could not load issuer settings: {{message}}",
    bundleTitle: "Issuer config bundle",
    bundleShow: "Show bundle",
    bundleHide: "Hide bundle",
    bundleHint:
      "The hosted issuer reads its config from files, not at runtime. Commit these to the issuer ops repo (openid4vc-poc-ops) and redeploy for this instance to serve the credentials and translations below.",
    bundleError: "Could not generate the issuer bundle.",
    bundleIssuer: "conf/issuer/{{instance}}.json",
    bundleDid: "conf/dids/{{instance}}-did.json",
    bundleMetadata: "conf/metadata/{{instance}}.json",
    bundleVct: "conf/vct/{{name}}.json",
  },
  walletUnit: {
    title: "Wallet unit attestation",
    intro:
      "As wallet provider, this deployment attests the organization's wallet unit to issuers and other business wallets (WE BUILD CS-05). Each attestation is short-lived and used once. Revoking the unit makes every attestation issued to it invalid.",
    states: {
      notIssued: "Not issued yet",
      active: "Active",
      revoked: "Revoked",
    },
    reasons: {
      owner_request: "Organization request",
      key_compromise: "Key compromise",
      cessation: "Company ended (owner identification revoked)",
      provider_delisted: "Provider not on the trusted list",
    },
    delistedHint:
      "The provider of this business wallet is not on the trusted list of wallet providers, so the validity of every wallet it provides is revoked. You can still view and export your data. Issuers may revoke credentials issued to this wallet. Once the provider is back on the list, this wallet gets a new wallet unit by itself.",
    ceasedHint:
      "The issuer revoked this organization's owner identification data because the company ended. The wallet is revoked and no new wallet unit can be activated.",
    loadError: "Could not load the wallet unit: {{message}}",
    createdAt: "Unit created",
    issuedCount: "Attestations issued",
    lastIssuedAt: "Last issued",
    revokedAt: "Revoked",
    reason: "Reason",
    revoke: "Revoke wallet unit",
    confirmRevoke:
      "Every attestation issued to this wallet unit becomes invalid, and no new ones are issued until you activate a new unit. Revoke it?",
    activateHint:
      "Activate a new wallet unit to issue attestations again. Its keys must not be the ones that were compromised.",
    activate: "Activate new wallet unit",
    keysInHsm: "Keys in HSM · {{levels}}",
    actionError: "The operation failed: {{message}}",
  },
  wscaWallet: {
    title: "Holder wallet (WSCA)",
    intro:
      "This organization holds received attestations in its own wallet-provider account. Holder-binding keys live in the wallet-provider HSM under sole control (SECDSA); the private key never leaves it.",
    notConfigured:
      "WSCA-backed holder binding is not enabled on this deployment.",
    loadError: "Could not load the wallet status: {{message}}",
    statusActivated: "Activated",
    accountId: "Account",
    certificateId: "Certificate",
    activatedAt: "Activated",
    rotatedAt: "Last rotated",
    activateHint:
      "Set a secret to activate the wallet. It is stored encrypted and used to sign holder-binding proofs autonomously; you only re-enter it to rotate.",
    secret: "Secret",
    confirmSecret: "Confirm secret",
    secretHint: "At least 5 digits.",
    secretInvalid: "The secret must be at least 5 digits.",
    secretMismatch: "The secrets do not match.",
    activate: "Activate wallet",
    activating: "Activating…",
    rotateTitle: "Rotate secret",
    rotateHint:
      "Re-key the wallet's certificate against a new secret. The account (and held credentials) are preserved.",
    currentSecret: "Current secret",
    newSecret: "New secret",
    currentRequired: "The current secret is required.",
    rotate: "Rotate secret",
    rotating: "Rotating…",
    actionError: "The operation failed: {{message}}",
  },
  themeSettings: {
    title: "Wallet theme",
    intro:
      "Give this organization's wallet its own look. Set the brand colours and, optionally, the navigation colours (to set the sidebar and top bar apart from the working surface), the wider palette, and the body font; the logo replaces the Yivi wordmark. Colours are automatically kept readable (WCAG AA) in both light and dark mode. Leave a field empty to keep the default.",
    brandGroup: "Brand",
    navGroup: "Navigation (optional)",
    paletteGroup: "Palette (optional)",
    typographyGroup: "Typography (optional)",
    logoGroup: "Logo",
    primaryColor: "Primary colour",
    accentColor: "Accent colour",
    sidebarColor: "Sidebar background",
    topbarColor: "Top bar background",
    textColor: "Text colour",
    surfaceColor: "Working surface",
    borderColor: "Border colour",
    linkColor: "Link colour",
    successColor: "Success colour",
    warningColor: "Warning colour",
    errorColor: "Error colour",
    font: "Body font",
    logo: "Logo",
    logoChoose: "Choose file",
    logoRemove: "Remove",
    logoHint: "PNG, JPEG, GIF, WebP or SVG, up to 512 KB.",
    logoTypeInvalid: "The logo must be a PNG, JPEG, GIF, WebP or SVG image.",
    logoTooLarge: "The logo must be 512 KB or smaller.",
    reset: "Reset",
    colorInvalid: "Colours must be a hex value like #1d4e89.",
    contrastFail:
      "The primary colour only reaches {{ratio}}:1 against text; pick a darker or lighter colour for at least 4.5:1 (WCAG AA).",
    preview: "Preview",
    previewButton: "Sample button",
    logoPreviewAlt: "Logo preview",
    loadError: "Could not load the wallet theme: {{message}}",
    saveError: "Could not save the wallet theme: {{message}}",
  },
  mailTemplates: {
    title: "Mail templates",
    intro:
      "Compose the mail this organization sends from blocks. Every message has its own layout per language, and a message you have not edited uses the default. The branding comes from the Wallet theme tab. The proofing mail takes its colour and logo from the Branding tab when set.",
    language: "Language",
    message: "Message",
    status: "Status",
    edit: "Edit",
    backToList: "Mail templates",
    customized: "Edited",
    default: "Default",
    variables: "Variables",
    variablesHint:
      "Click a variable to insert it where you last typed. Only these are filled in for this message.",
    fields: {
      subject: "Subject",
      preheader: "Preview line",
    },
    layout: "Layout",
    blocks: {
      logo: "Logo",
      heading: "Heading",
      paragraph: "Paragraph",
      button: "Button",
      qr: "QR code",
      divider: "Divider",
      footer: "Footer",
    },
    blockFields: {
      text: "Text",
      label: "Button label",
      url: "Button link",
      linkFallback: "Link introduction",
    },
    blockHints: {
      logo: "Shows the organization name in the mail's branding.",
      divider: "A horizontal line between blocks.",
    },
    kinds: {
      credential_offer: "Credential offer",
      credential_revoked: "Credential revoked",
      event_notification: "Event notification",
      identity_overdue: "Identity overdue",
      identity_proofing_requested: "Identity proofing requested",
      identity_reminder: "Identity reminder",
      identity_requested: "Identification requested",
      mandate_granted: "Mandate granted",
      mandate_revoked: "Mandate revoked",
      invitation: "Member invitation",
      postguard_file: "Encrypted file",
      signature_declined: "Signature declined",
      signature_requested: "Signature request",
      signed_document: "Signed document",
      smtp_test: "SMTP test",
      vog_expired: "VOG expired",
      vog_reminder: "VOG reminder",
      vog_requested: "VOG requested",
    },
    kindDescriptions: {
      credential_offer:
        "Sent to a person when this organization issues them a credential.",
      credential_revoked:
        "Sent to a person when this organization revokes a credential it issued them, with the reason.",
      event_notification:
        "Sent to this organization's admins when something happens that they subscribed to.",
      identity_overdue:
        "Sent to a member whose re-identification deadline has passed, on the reminder cadence.",
      identity_proofing_requested:
        "Sent to a person when a member asks them to verify their identity with their document and face.",
      identity_reminder:
        "Sent to a member ahead of their re-identification deadline.",
      identity_requested:
        "Sent to a member when an admin asks them to re-confirm their identity now.",
      mandate_granted:
        "Sent to a member who was granted a mandate, linking to the business wallet.",
      mandate_revoked:
        "Sent to a member whose mandate was revoked, with the reason when one was given.",
      invitation: "Sent to someone invited to join this organization.",
      postguard_file:
        "Sent to a recipient of an encrypted file, when this organization mails through its own SMTP server.",
      signature_declined:
        "Sent to a request's creator when a selected signer declines to sign.",
      signature_requested:
        "Sent to a member selected to co-sign a document, linking them to the signing page.",
      signed_document:
        "Sent to a recipient with the completed co-signed document attached as a PDF.",
      smtp_test: "The test an admin sends to check the SMTP settings.",
      vog_expired: "Sent to a member whose VOG has expired.",
      vog_reminder: "Sent to a member ahead of their VOG expiring.",
      vog_requested:
        "Sent to a member when an admin asks them to submit a VOG now.",
    },
    locales: {
      en: "English",
      nl: "Dutch",
    },
    addBlock: "Add block",
    removeBlock: "Remove block {{number}}",
    moveBlockUp: "Move block {{number}} up",
    moveBlockDown: "Move block {{number}} down",
    qrFields: {
      url: "QR code link",
      label: "Caption (optional)",
    },
    qrHint:
      "The QR code encodes one link variable or a full https:// address. Use the same link as a button so both open the same page.",
    buttonHint:
      "The button link is either one link variable or a full https:// address. The link introduction is the small line above the plain link shown under the button.",
    preview: "Preview",
    previewSubject: "Subject:",
    previewFrameTitle: "Rendered message",
    previewEmpty: "Refresh the preview to see the message.",
    previewBlocked: "Fix the fields above to preview your changes.",
    refreshPreview: "Refresh preview",
    showText: "Plain text",
    showHtml: "Rendered",
    revert: "Revert to default",
    revertTitle: "Revert this template?",
    revertConfirm:
      "The default wording is used again for this message and language. Your version is not kept.",
    sendTest: "Send a test",
    sendTestHint:
      "Sends this message with sample values, so you can check it in an inbox.",
    testRecipient: "Recipient address",
    send: "Send test",
    testNotConfigured:
      "Configure and save the SMTP settings before sending a test.",
    testError: "Could not send the test: {{message}}",
    problems: {
      unknownPlaceholder:
        "{{placeholder}} is not a variable of this message, so it would not be filled in.",
      malformedPlaceholder:
        "One of the placeholders is written incorrectly. Put two braces around the variable name, with no spaces inside it.",
      required: "This field is required.",
      buttonUrlShape:
        "Use one link variable on its own, or a full https:// address.",
      noBlocks: "Add at least one block to the layout.",
      needsContent: "The layout needs at least one heading or paragraph.",
      tooManyBlocks: "A layout can have at most {{max}} blocks.",
    },
    loadError: "Could not load the mail templates: {{message}}",
    saveError: "Could not save the template: {{message}}",
    resetError: "Could not revert the template: {{message}}",
    previewError: "Could not render the preview: {{message}}",
  },
  emailSettings: {
    title: "E-mail delivery",
    subtitle: "SMTP settings for credential offers and notifications",
    adminOnly: "Only organization admins can manage e-mail settings.",
    loadError: "Could not load e-mail settings: {{message}}",
    heading: "SMTP server",
    description:
      "Configure the SMTP server used to deliver credential offers and notifications on behalf of this organization.",
    host: "Host",
    hostPlaceholder: "e.g. smtp.example.com",
    port: "Port",
    username: "Username",
    usernameOAuthHint:
      "The mailbox to send as. Leave blank to use the from address.",
    password: "Password",
    passwordPlaceholder: "SMTP password",
    passwordUnchanged: "Leave blank to keep the current password",
    authMechanism: "Authentication",
    authMechanisms: {
      plain: "Username and password",
      xoauth2: "Microsoft 365 (OAuth2)",
    },
    xoauth2Hint:
      "Microsoft 365 uses smtp.office365.com on port 587. Basic authentication is switched off for most tenants, so mail is sent with an access token instead of a password.",
    tenantId: "Directory (tenant) ID",
    tenantIdPlaceholder: "e.g. 00000000-0000-0000-0000-000000000000",
    clientId: "Application (client) ID",
    clientIdPlaceholder: "e.g. 11111111-1111-1111-1111-111111111111",
    clientSecret: "Client secret",
    clientSecretPlaceholder: "Client secret value",
    clientSecretUnchanged: "Leave blank to keep the stored secret",
    appRegistrationHint:
      "Register an application in Microsoft Entra ID, grant it the Office 365 Exchange Online permission SMTP.SendAsApp with admin consent, and allow it to send as the mailbox above.",
    credentialsRequired:
      "Enter the tenant ID and application (client) ID before enabling sending.",
    clientSecretRequired: "Enter a client secret before enabling sending.",
    fromName: "From name",
    fromNamePlaceholder: "e.g. Acme B.V.",
    fromAddress: "From address",
    fromAddressPlaceholder: "e.g. no-reply@example.com",
    enabled: "Send e-mail through this server",
    saveError: "Could not save e-mail settings: {{message}}",
    testHeading: "Send a test e-mail",
    testDescription:
      "Send a test message to confirm the SMTP settings are correct.",
    testPlaceholder: "you@example.com",
    sendTest: "Send test",
    testNotConfigured:
      "Configure and save the SMTP settings before sending a test.",
    testError: "Could not send the test e-mail: {{message}}",
  },
  slackSettings: {
    loadError: "Could not load the Slack settings: {{message}}",
    heading: "Slack webhook",
    description:
      "Events this organization subscribed to are posted into a Slack channel through an incoming webhook. Create one in Slack and paste its URL here.",
    webhookUrl: "Webhook URL",
    webhookPlaceholder: "https://hooks.slack.com/services/…",
    webhookUnchanged: "Leave blank to keep the current webhook URL",
    webhookStored:
      "A webhook URL is stored. It is treated as a secret, so it is not shown again after saving.",
    enabled: "Post notifications to this webhook",
    enabledNeedsWebhook: "Add a webhook URL first.",
    remove: "Remove webhook",
    saveError: "Could not save the Slack settings: {{message}}",
    noEncryptionKey:
      "This deployment has no Slack encryption key, so a webhook URL cannot be stored. Ask the administrator to set one.",
    testHeading: "Send a test notification",
    testDescription:
      "Post a test message to confirm it arrives in the right channel.",
    sendTest: "Send test notification",
    testNotConfigured:
      "Save a webhook URL and switch posting on before sending a test.",
    testRefused: "Slack did not accept the test notification: {{message}}",
    testError: "Could not send the test notification: {{message}}",
  },
  teamsSettings: {
    loadError: "Could not load the Microsoft Teams settings: {{message}}",
    heading: "Microsoft Teams webhook",
    description:
      "Events this organization subscribed to are posted into a Teams channel through a webhook. Create one in Teams and paste its URL here.",
    webhookUrl: "Webhook URL",
    webhookPlaceholder: "https://…webhook.office.com/webhookb2/…",
    webhookHint:
      "Both kinds of URL work: a Workflows webhook (logic.azure.com or powerplatform.com) and an older connector webhook (webhook.office.com).",
    webhookUnchanged: "Leave blank to keep the current webhook URL",
    webhookStored:
      "A webhook URL is stored. It is treated as a secret, so it is not shown again after saving.",
    enabled: "Post notifications to this webhook",
    enabledNeedsWebhook: "Add a webhook URL first.",
    remove: "Remove webhook",
    saveError: "Could not save the Microsoft Teams settings: {{message}}",
    noEncryptionKey:
      "This deployment has no Microsoft Teams encryption key, so a webhook URL cannot be stored. Ask the administrator to set one.",
    testHeading: "Send a test notification",
    testDescription:
      "Post a test message to confirm it arrives in the right channel.",
    sendTest: "Send test notification",
    testNotConfigured:
      "Save a webhook URL and switch posting on before sending a test.",
    testRefused:
      "Microsoft Teams did not accept the test notification: {{message}}",
    testError: "Could not send the test notification: {{message}}",
  },
  cscSettings: {
    loadError: "Could not load the signing provider settings: {{message}}",
    heading: "CSC signing provider",
    description:
      "Documents are signed through a signing provider that speaks the Cloud Signature Consortium (CSC) API v2. The built-in signing service works without setup; connect a remote QTSP instead to create qualified signatures.",
    providerKind: "Provider",
    kinds: {
      yivi: "Built-in signing service (recommended)",
      sample: "Sample QTSP (self-hosted)",
      custom: "Custom CSC endpoint",
    },
    sampleHint:
      "The sample provider is the bundled reference QTSP. Run it with `docker compose --profile signer up`; it listens on http://localhost:8085.",
    builtInHint:
      "The wallet's own signing service, and the default. Signers identify with the Yivi app, using their passport, identity card, residence permit or registered personal data (BRP), and sign with an advanced electronic signature. There is nothing to configure.",
    builtInUnavailable:
      "This deployment does not run the built-in signing service. Choose another provider.",
    baseUrl: "CSC base URL",
    baseUrlPlaceholder: "https://qtsp.example.org",
    clientId: "OAuth client ID",
    clientIdPlaceholder: "Client ID registered at the QTSP",
    clientIdHint:
      "The OAuth client the wallet uses to authorize signing. Not needed for the connection test.",
    clientSecret: "OAuth client secret",
    secretPlaceholder: "Client secret value",
    secretUnchanged: "Leave blank to keep the stored secret",
    secretStored:
      "A client secret is stored. It is treated as a secret, so it is not shown again after saving.",
    secretHint:
      "Stored encrypted at rest. Needed for the signing flow, not the connection test.",
    enabled: "Enable this signing provider",
    enabledNeedsUrl: "Enter a CSC base URL first.",
    noEncryptionKey:
      "This deployment has no CSC encryption key, so a client secret cannot be stored. Ask the administrator to set CSC_ENCRYPTION_KEY.",
    saveError: "Could not save the signing provider settings: {{message}}",
    testHeading: "Test the connection",
    testDescription:
      "Call the provider's /csc/v2/info to confirm the endpoint is reachable and speaks CSC v2.",
    testConnection: "Test connection",
    testNotConfigured: "Save a CSC base URL before testing the connection.",
    testOk: "Connected to {{name}} (CSC {{specs}}).",
    testFailed: "The CSC endpoint did not accept the connection: {{message}}",
    testError: "Could not test the connection: {{message}}",
  },
  departments: {
    heading: "Departments",
    description: "Organize members into departments within your organization.",
    namePlaceholder: "e.g. Engineering",
    add: "Add department",
    adding: "Adding…",
    empty: "No departments yet.",
    loadError: "Could not load departments: {{message}}",
    save: "Save",
    rename: "Rename",
    delete: "Delete",
    nameTaken: "A department with that name already exists.",
    inUse: "This department still has members. Reassign them first.",
    error: "Something went wrong: {{message}}",
  },
  euPoa: {
    issue: "Issue as EU-PoA",
    title: "Issue as EU power of attorney",
    intro:
      "Gives {{attorney}} a signed EU power of attorney (EU-PoA) they can show to others outside this wallet. Each power becomes its own credential. Revoking the mandate revokes them too.",
    loading: "Loading what the wallet already knows…",
    loadError: "Could not load the mandate: {{message}}",
    submit_one: "Issue 1 credential",
    submit_other: "Issue {{count}} credentials",
    submitNone: "Issue",
    powers: {
      legend: "Powers",
      hint: "Only these six powers exist in the EU-PoA. One credential is issued per power.",
      formation: "Forming companies",
      constitution: "Changing the instrument of constitution and the statutes",
      branches: "Registering and closing branches",
      conversions: "Cross-border conversions",
      mergers: "Cross-border mergers",
      divisions: "Cross-border divisions",
    },
    principal: {
      heading: "Principal",
      explain:
        "The person who gives this power on behalf of the company: you, as the grantor of the mandate.",
    },
    attorney: {
      heading: "Attorney",
      explain:
        "The person who receives this power and holds the credential. Not a lawyer: the EU-PoA calls the authorised person the attorney.",
    },
    company: {
      heading: "Company",
      legalName: "Legal name",
      euid: "EUID",
      legalForm: "Legal form",
      legalFormHint: "For example B.V. or N.V.",
      registerName: "Business register",
      registerLocation: "Register location",
      registeredOffice: "Registered office",
      jurisdiction: "Country of incorporation",
      countryHint: "Two-letter country code, for example NL.",
    },
    person: {
      name: "Name",
      dateOfBirth: "Date of birth",
      placeOfBirth: "Place of birth",
      documentKind: "Identity document",
      documentNumber: "Document number",
      fullAddress: "Home address",
    },
    source: {
      register: "From the KVK register",
      identity: "From the identity check",
      account: "From their account",
      org: "From the organization",
    },
    documentKinds: {
      passport: "Passport",
      national_id_card: "Identity card",
      residence_permit: "Residence permit",
      driving_license: "Driving licence",
    },
    terms: {
      heading: "Terms",
      substitution: "May the attorney pass this power on?",
      substitutions: {
        not_allowed: "No",
        allowed: "Yes",
      },
      validUntil: "Valid until",
      validUntilHint: "At most until the mandate ends.",
      validUntilMandate: "At most until the mandate ends on {{date}}.",
      signingPlace: "Place of signing",
      applicableLaw: "Governing law",
    },
    delivery: "The offer is e-mailed to the attorney.",
    blockers: {
      mandate_not_active:
        "This mandate is no longer active, so it cannot be issued.",
      attorney_not_member:
        "The holder is no longer a member of this organization.",
      attorney_not_verified:
        "The holder has not verified their identity yet. The EU-PoA must match their identity document, so they verify first.",
      attorney_identity_blocked:
        "The holder's identity confirmation is overdue. They have to confirm it again before they can receive credentials.",
      eu_poa_template_missing:
        "Import the EU-PoA rulebook under Attestations and create a template for it first.",
    },
    errors: {
      required: "Fill this in.",
      powerRequired: "Choose at least one power.",
      notInFuture: "The end has to be after today.",
      afterMandate: "The end cannot be after the mandate ends.",
      notGrantor: "Only the person who granted this mandate can issue it.",
      authorityRequired:
        "You may no longer issue powers for this organization.",
      other: "Something went wrong: {{message}}",
    },
    issued: "EU-PoA",
  },
  myAuthority: {
    heading: "Your authority",
    director:
      "The trade register lists you as a director, so you may act for this organization and grant mandates.",
    manage: "Manage mandates",
    grantedBy: "granted by {{name}}",
    claimIntro:
      "Are you listed as a director in the trade register? Claim your place to act for this organization. We check it against your verified name and date of birth.",
    claim: "This is me",
    errors: {
      mismatch:
        "Your verified name or date of birth does not match this director in the trade register.",
      notVerified:
        "Verify your identity in this organization first, then claim your place.",
      claimed:
        "This place is already claimed, or you already hold one in this organization.",
      other: "Could not claim this place: {{message}}",
    },
  },
  mandates: {
    heading: "Mandate register",
    description:
      "Who may act on this organization's behalf, and within what bounds. Revoked and expired mandates stay listed, so the register keeps the whole history.",
    grant: "Grant mandate",
    grantTitle: "Grant a mandate",
    revoke: "Revoke",
    revokeTitle: "Revoke a mandate",
    empty: "No mandates have been granted yet.",
    loadError: "Could not load the mandate register: {{message}}",
    delegatedFrom: "Delegated from {{holder}}'s mandate",
    grantorGone: "Account removed",
    validityFrom: "From {{from}}, no end date",
    validityRange: "{{from}} to {{until}}",
    revokeIntro:
      "This ends the mandate held by {{holder}} ({{type}}). The register keeps the row, marked revoked.",
    cascadeWarning_one: "One mandate delegated from this one ends with it:",
    cascadeWarning_other:
      "{{count}} mandates delegated from this one end with it:",
    cascadeSeparator: ", ",
    jointAuthorityNote:
      "The register lists you as a director who can only act together with another one, so you cannot grant a mandate on your own. Granting one together is not built yet. Until it is, this screen shows you the register only.",
    noAuthorityNote:
      "Granting and revoking is for a legal representative from the trade register, or the holder of an active organization-wide full mandate. Being an admin here is not a basis for it.",
    columns: {
      holder: "Holder",
      grantedBy: "Granted by",
      type: "Type",
      scope: "Scope",
      validity: "Validity",
      status: "Status",
      actions: "Actions",
    },
    types: {
      full: "Full",
      administrative: "Administrative",
    },
    typeHints: {
      full: "Act on the organization's behalf generally.",
      administrative: "Assign roles and responsibilities within the scope.",
    },
    scopes: {
      organization: "Whole organization",
      department: "One department",
    },
    statuses: {
      pending: "Pending",
      active: "Active",
      revoked: "Revoked",
      expired: "Expired",
    },
    form: {
      grantee: "Holder",
      granteeHint: "The holder has to be a member of this organization.",
      granteeRequired: "Choose who holds the mandate.",
      selectGrantee: "Choose a member",
      type: "Type",
      scope: "Scope",
      scopeHint:
        "A mandate covers the whole organization or one department. Narrowing it to a single resource domain is not available yet.",
      selectDepartment: "Choose a department",
      departmentRequired: "Choose the department the mandate is confined to.",
      validFrom: "Valid from",
      validFromHint: "Leave empty to start now.",
      validUntil: "Valid until",
      validUntilHint: "Leave empty for no end date.",
      emptyWindow: "The end has to be after the start.",
      endInPast: "The end has to be in the future.",
      when: "When it takes effect",
      immediately: "Immediately",
      onADate: "On a date",
      effectiveAt: "Effective from",
      effectiveAtHint:
        "The mandate stays active until then and expires on its own. Has to be in the future.",
      effectiveAtRequired: "Pick when the revocation takes effect.",
      effectiveAtPast:
        "That moment has passed. Pick a later one, or choose Immediately.",
      reason: "Reason (optional)",
      reasonHint: "Recorded in the audit log with the revocation.",
    },
    errors: {
      granteeNotMember: "That person is not a member of this organization.",
      departmentNotFound: "That department no longer exists.",
      overDelegation:
        "A delegated mandate cannot go beyond the mandate it is cut from. Lower the type, keep the same department, or shorten the validity.",
      authorityRequired: "You may not manage this mandate.",
      inactive: "This mandate has already ended, so it cannot be revoked.",
      notFound: "This mandate no longer exists.",
      withdrawn:
        "Your own mandate for this organization is no longer active, so the register is closed to you. A legal representative can grant you a new one.",
      other: "Something went wrong: {{message}}",
    },
  },
  adminDashboard: {
    title: "Platform admin",
    subtitle: "Manage organizations across the deployment",
    stats: {
      organizations: "Organizations",
      organizationsHint: "Total in this deployment",
    },
    viewAll: "View all organizations",
  },
  walletReadOnly: {
    suspended:
      "This wallet is suspended. You can read and export everything in it, but nothing new can be sent, requested, issued or signed.",
    revoked:
      "This wallet is revoked. You can read and export everything in it, but nothing new can be sent, requested, issued or signed.",
  },
  testMode: {
    banner:
      "Test mode: identity checks in this organization are test sessions, kept apart from its real ones.",
    label: "Test",
    live: "Live",
    hostedNotice: "Test session: {{organization}} is testing this check.",
    column: "Mode",
    switchToTest: "Switch to test",
    switchToLive: "Switch to live",
    confirmTestTitle: "Put {{name}} in test mode?",
    confirmTestMessage:
      "Its new identity checks become test sessions. Its real sessions are hidden until it is live again; nothing is deleted.",
    confirmLiveTitle: "Make {{name}} live?",
    confirmLiveMessage:
      "Its new identity checks are real again. Its test sessions are hidden, and shown again if it goes back to test mode; retention still deletes them on schedule.",
  },
  allOrganizations: {
    title: "Organizations",
    count_one: "{{count}} organization",
    count_other: "{{count}} organizations",
    searchPlaceholder: "Search organizations",
    loadError: "Could not load organizations: {{message}}",
    columnOrganization: "Organization",
    columnKvk: "KVK number",
    columnActions: "Actions",
    noMatch: "No organizations match your search.",
    none: "No organizations found.",
    create: "Create organization",
    delete: "Delete organization",
    confirmDelete:
      "Delete “{{name}}”? This permanently removes the organization and all its members, invitations, wallet and messages.",
  },
  rootEmpty: {
    title: "No organizations yet",
    body: "You are not a member of any organization. Contact your administrator to get access.",
  },
  credentialRequests: {
    title: "Credential requests",
    subtitle:
      "Ask other organizations for credentials over secure delivery, and decide on what they ask of you.",
    newRequest: "Request credentials",
    adminOnly: "Only administrators can see and decide on credential requests.",
    loadError: "Could not load credential requests: {{message}}",
    tabs: {
      incoming: "Incoming",
      sent: "Sent",
    },
    incoming: {
      description:
        "Other organizations asking your organization for credentials. Approving shares exactly what they asked for, from the credentials your organization holds. The requester is named by its certificate.",
      empty: "No requests are waiting for a decision.",
      pending: "Awaiting decision",
      expires: "Expires {{when}}",
      shares: "Shares: {{claims}}",
      sharesNoClaims: "Shares that your organization holds this credential",
      approve: "Approve and share",
      decline: "Decline",
      confirmApprove:
        "Share the requested credentials with {{verifier}}? This cannot be undone.",
      confirmDecline:
        "Decline the request from {{verifier}}? Nothing is shared.",
    },
    sent: {
      empty: "Your organization has not requested any credentials yet.",
      to: "To {{recipient}}",
      fetched: "opened by the recipient's wallet",
      notFetched: "not yet received",
      asked: "Asked for: {{claims}}",
      noClaims: "Asked for the credential itself, no claims",
      issuer: "Issuer",
      status: {
        sent: "Waiting for answer",
        completed: "Answered",
        failed: "Failed",
        expired: "Expired",
      },
      failure: {
        qerdsSendFailed: "The request could not be delivered.",
        verificationFailed:
          "The answer could not be verified, so nothing was kept.",
        incompleteResponse:
          "The answer did not contain every requested credential.",
      },
    },
    form: {
      title: "Request credentials",
      from: "From",
      fromDefault: "Default address",
      recipient: "Recipient address",
      recipientPlaceholder: "organization@qerds.example",
      credentials: "Credentials",
      vct: "Credential type",
      vctPlaceholder: "Credential type, e.g. nl.kvk.registration",
      claims: "Claims",
      claimsPlaceholder: "Claims, comma separated (optional)",
      addCredential: "Add credential",
      removeCredential: "Remove credential",
      template: "Template",
      templateNone: "No template",
      deleteTemplate: "Delete template",
      saveAsTemplate: "Save as template",
      templateName: "Template name",
      templateNamePlaceholder:
        "Template name, e.g. Beschikking beschermingsbewind",
      saveTemplate: "Save",
      send: "Send request",
      note: "The request is signed as {{org}} and sent over secure delivery. The recipient's administrator decides whether to share.",
      errors: {
        recipientRequired: "Enter the recipient's address.",
        recipientInvalid: "Enter a valid address.",
        vctRequired: "Enter a credential type.",
        vctInvalid: "A credential type cannot contain spaces.",
        claimInvalid: "A claim name cannot contain spaces.",
        tooManyClaims: "Ask for at most 50 claims per credential.",
        templateNameRequired: "Enter a name for the template.",
        templateNameTooLong: "Use at most 120 characters.",
        templateNameTaken: "A template with this name already exists.",
      },
    },
  },
  qerds: {
    title: "Secure delivery",
    subtitle:
      "Legally-binding messages via the qualified electronic registered delivery service",
    newMessage: "New message",
    checkInbox: "Check inbox",
    checking: "Checking…",
    loadError: "Could not load messages: {{message}}",
    emptyInbox: "No messages received yet.",
    emptyOutbox: "No messages sent yet.",
    unread_one: "{{count}} unread message",
    unread_other: "{{count}} unread messages",
    unreadItem: "Unread",
    tabs: {
      inbox: "Inbox",
      outbox: "Sent",
    },
    columns: {
      subject: "Subject",
      from: "From",
      to: "To",
      status: "Status",
      when: "When",
    },
    direction: {
      inbound: "Received",
      outbound: "Sent",
    },
    message: {
      title: "Message",
      notFound: "This message could not be found.",
      fromLine: "From {{address}}",
      toLine: "To {{address}}",
      content: "Message",
      noBody: "This message has no body text.",
      providerRef: "Provider reference",
      sentAt: "Sent",
      deliveredAt: "Delivered",
    },
    offer: {
      title: "Credential offer",
      status: {
        accepting: "Accepting…",
        accepted: "Added to the wallet",
        declined: "Declined",
        failed: "No longer accepted by the issuer",
      },
      review: "Review in Attestations",
      rawEnvelope: "Raw envelope",
    },
    evidence: {
      title: "Delivery evidence",
      description:
        "Tamper-evident proof of sending and receipt, each carrying a qualified timestamp.",
      empty: "No evidence has been recorded for this message yet.",
      stampedAt: "Qualified timestamp: {{when}}",
      raw: "Raw evidence",
      types: {
        submissionAccepted: "Submission accepted",
        submissionRejected: "Submission rejected",
        relayAccepted: "Accepted by the recipient's provider",
        relayRejected: "Rejected by the recipient's provider",
        relayForwarded: "Sent on to the recipient's provider",
        deliveryAttempted: "Waiting for the recipient",
        deliveryConfirmed: "Delivered",
        deliveryFailed: "Delivery failed",
        deliveryExpired: "Delivery expired",
        retrievalConfirmed: "Retrieved by the recipient",
        retrievalTimeout: "Not retrieved in time",
        acceptanceConfirmed: "Accepted by the recipient",
        acceptanceRejected: "Rejected by the recipient",
      },
    },
    compose: {
      title: "New message",
      subtitle:
        "Send a legally-binding message through the registered delivery service.",
      send: "Send",
      sending: "Sending…",
      from: "From",
      fromDefaultOption: "{{address}} (default)",
      chooseContact: "Choose from address book…",
      noAddressPlaceholder: "No digital address provisioned",
      recipient: "Recipient",
      recipientPlaceholder: "recipient@example.eu",
      subjectLabel: "Subject",
      bodyLabel: "Message",
      attachmentsLabel: "Attachments",
      addAttachment: "Add attachment",
      removeAttachment: "Remove {{name}}",
      tooManyAttachments: "You can attach at most {{max}} files.",
      attachmentTooLarge: "Each attachment must be {{size}} or smaller.",
      attachmentsTooLarge: "Attachments must total {{size}} or less.",
      note: "Delivery is asynchronous: once accepted, evidence and delivery receipts arrive over time.",
      recipientRequired: "Enter a recipient address.",
      recipientInvalid: "Enter a valid recipient address.",
      subjectRequired: "Enter a subject.",
      noSenderAddress:
        "Your organization has no default digital address. Provision one first.",
      error: "Could not send message: {{message}}",
    },
    attachments: {
      title: "Attachments",
      download: "Download",
      downloadError: "Could not download the attachment. Please try again.",
    },
    addresses: {
      title: "Digital address",
      subtitle: "Your organization's address for registered delivery",
      heading: "Digital address",
      description:
        "Other organizations reach yours at this address for registered delivery. It is your KVK number as WE BUILD writes it, the one id other business wallets know your company by.",
      empty: "No digital address provisioned yet.",
      default: "Default",
      loadError: "Could not load the address: {{message}}",
    },
    contacts: {
      title: "Contacts",
      subtitle: "Saved recipients for registered delivery",
      heading: "Contacts",
      description:
        "An interim address book until the European Digital Directory is available: save recipients (name + digital address) to reuse when composing.",
      namePlaceholder: "e.g. City of Utrecht",
      addressPlaceholder: "recipient@example.eu",
      legalNamePlaceholder: "Legal name (optional)",
      kvkPlaceholder: "KVK number (optional)",
      euidPlaceholder: "EUID (optional)",
      kvkLabel: "KVK {{kvk}}",
      add: "Add contact",
      adding: "Adding…",
      delete: "Delete",
      empty: "No contacts saved yet.",
      loadError: "Could not load contacts: {{message}}",
      taken: "A contact with that address already exists.",
      invalidEuid: "That is not a valid EUID. Use a form like NLNHR.12345678.",
      error: "Something went wrong: {{message}}",
    },
  },
  attestations: {
    title: "Attestations",
    subtitle:
      "Issue and manage verifiable credentials for members and external recipients.",
    newTemplate: "New template",
    issue: "Issue attestation",
    qualified: "Qualified",
    credentialImageAlt: "Credential image",
    loadError: "Could not load attestations: {{message}}",
    walletActivation: {
      badge: "Action needed",
      title: "Activate your organization wallet",
      body: "Credentials offered to your organization cannot be received until you activate the organization wallet. An offer that arrives first is kept and delivered once the wallet is active.",
      action: "Activate wallet",
    },
    tabs: {
      templates: "Templates",
      issued: "Issued",
      held: "Wallet",
      schemas: "Schemas",
      keys: "Keys",
    },
    templates: {
      empty: "No templates yet.",
      moreAttributes: "+{{count}}",
      issuedCount_one: "{{count}} issued",
      issuedCount_other: "{{count}} issued",
      issueAction: "Issue →",
      delete: "Delete template",
      confirmDelete: "Delete template “{{name}}”?",
    },
    issued: {
      empty: "No attestations issued yet.",
      cancel: "Cancel offer",
      revoke: "Revoke",
      revokeDialog: {
        title: "Revoke credential",
        hint: "The holder is told this credential is revoked, and why. Revoking cannot be undone.",
        reasonLabel: "Reason",
        reasonPlaceholder: "Why is it revoked? The holder reads this.",
        confirm: "Revoke credential",
      },
      columns: {
        recipient: "Recipient",
        schema: "Schema",
        status: "Status",
        issued: "Issued",
        actions: "Actions",
      },
    },
    offers: {
      title: "Waiting for your decision",
      description:
        "These credentials were offered to your organization. Accepting adds one to the wallet; declining leaves it out.",
      memberTitle: "Waiting for an administrator's decision",
      memberDescription:
        "These credentials were offered to your organization. An organization admin decides whether each one is added to the wallet.",
      from: "Offered by {{sender}}",
      pending: "Awaiting decision",
      accept: "Accept",
      decline: "Decline",
      confirmDecline:
        "Decline “{{name}}” from {{sender}}? The credential will not be added to the wallet.",
      unnamedCredential: "Credential",
      loadError: "Could not load the offers: {{message}}",
    },
    held: {
      chip: "{{label}}  {{count}}",
      shown_one: "{{shown}} of {{count}} credential",
      shown_other: "{{shown}} of {{count}} credentials",
      noMatchHint: "Try another filter or clear the search.",
      credentialCount_one: "{{count}} credential",
      credentialCount_other: "{{count}} credentials",
      line: {
        revoked: "revoked by the issuer",
        expired: "expired {{date}}",
        expiring_zero: "expires today",
        expiring_one: "expires in {{count}} day",
        expiring_other: "expires in {{count}} days",
      },
      reason: {
        revoked: "On the issuer's status list",
        revokedChecked: "Found revoked {{date}}",
        expired_zero: "Expired today",
        expired_one: "Expired {{count}} day ago",
        expired_other: "Expired {{count}} days ago",
        expiring: "Renew before {{date}}",
      },
      banner: {
        revoked: "Revoked by the issuer",
        revokedChecked: "Revoked by the issuer, seen {{date}}",
        revokedBody:
          "The issuer placed this credential on its status list. It can no longer be presented: any requester checking the status list rejects it.",
        expired: "Expired on {{date}}",
        expiredBody:
          "The attributes below are still readable, but requesters reject it until you receive a fresh one from the issuer.",
        expiring: "Expires on {{date}}",
        expiringBody:
          "Ask the issuer for a new one before that date to avoid an interruption.",
        valid: "Valid until {{date}}",
        validForever: "Valid, does not expire",
        validBody:
          "Its signature and issuer were verified when it arrived, and its status is re-checked against the issuer's status list.",
        validNoStatusBody:
          "Its signature and issuer were verified when it arrived. The issuer publishes no status list for it, so it cannot be revoked.",
      },
      history: {
        received: "Received",
        via: "via {{source}}",
        from: "from {{sender}}",
        acceptedBy: "accepted by {{name}}",
        revoked: "Revoked by the issuer",
        revokedDetail: "found on its status list",
        reinstated: "Valid again",
        reinstatedDetail: "the issuer's status list no longer flags it",
        checked: "Status list checked",
        checkedRevoked: "revoked",
        checkedValid: "not revoked",
      },
      checks: {
        signature: "Signature valid",
        issuerTrusted: "Issuer trusted",
        atReceipt: "at receipt, {{date}}",
        seeded: "Seeded demo credential, not verified",
        noStatusList: "No status list: it cannot be revoked",
        revoked: "Revoked on the issuer's status list",
        notRevoked: "Not on the status list",
        checked: "checked {{when}}",
        outsideValidity: "Outside its validity period",
        expired: "expired {{date}}",
        withinValidity: "Within its validity period",
        lastChecked: "last checked {{when}}",
      },
      empty: "No credentials received yet.",
      noMatch: "No credentials match your search.",
      delete: "Remove",
      confirmDelete: "Remove credential “{{name}}”?",
      viewDetail: "View {{name}} details",
      search: "Search by name, type or issuer…",
      reset: "Reset",
      fields: {
        validUntil: "Valid until",
        issuer: "Issued by",
        source: "Received via",
        received: "Received",
      },
      sections: {
        attention: "Needs attention",
        valid: "Valid",
      },
      status: {
        valid: "Valid",
        expiringSoon: "Expiring soon",
        expired: "Expired",
        revoked: "Revoked",
      },
      filters: {
        all: "All",
        status: "Status",
        source: "Received via",
        allSources: "All sources",
      },
      sources: {
        qerds: "QERDS",
        openid4vci: "OpenID4VCI",
        bootstrap: "Onboarding",
      },
      detail: {
        byline: "Issued by {{issuer}} · received {{received}} via {{source}}",
        export: "Export as JSON",
        recheck: "Re-check status",
        attributeCount_one: "{{count}} attribute",
        attributeCount_other: "{{count}} attributes",
        attributesNote:
          "Attributes are stored only on your own wallet infrastructure. Each disclosure is logged in the audit log.",
        history: "History",
        provenance: "Provenance",
        checks: "Checks",
        issuerEndpoint: "Issuer endpoint",
        format: "Format",
        receivedVia: "{{date}} · via {{source}}",
        validity: "Validity",
        validityRevoked: "{{validity}}, revoked",
        heldBy: "Held by",
        heldByValue: "{{org}} business wallet",
        title: "Credential",
        notFound: "This credential is not in the wallet.",
        type: "Credential type",
        attributes: "Attributes",
        noAttributes: "This credential discloses no attributes.",
        doesNotExpire: "Does not expire",
        rulebookMatch: "Matches the WE BUILD {{rulebook}} rulebook.",
        rulebookMismatch:
          "Does not match the WE BUILD {{rulebook}} rulebook. Other WE BUILD wallets may refuse it.",
      },
    },
    schemas: {
      empty: "No schemas yet.",
      newAction: "New schema",
      delete: "Delete schema",
      confirmDelete: "Delete schema “{{name}}”?",
    },
    rulebooks: {
      openAction: "Import from WE BUILD",
      title: "Import a WE BUILD rulebook",
      intro:
        "A rulebook schema follows the WE BUILD attestation rulebook exactly. Its type and attributes are fixed, and every credential issued from it is checked against the rulebook.",
      import: "Import",
      imported: "Imported",
      importError: "Could not import the rulebook: {{message}}",
      aboutOrganization: "About an organization",
      aboutPerson: "About a person",
      attributeCount_one: "{{count}} attribute",
      attributeCount_other: "{{count}} attributes",
      tag: "WE BUILD",
    },
    keys: {
      empty: "No keys yet.",
      add: "Add key",
      suspend: "Suspend",
      revoke: "Revoke",
      labelLabel: "Label",
      labelPlaceholder: "e.g. Default signing key",
      kindLabel: "Kind",
      providerRef: "Provider reference",
      error: "Could not add the key: {{message}}",
      kinds: {
        walletManaged: "Wallet-managed",
        qualifiedCertificate: "Qualified certificate",
      },
    },
    schemaForm: {
      createTitle: "New schema",
      editTitle: "Edit schema",
      create: "Create schema",
      save: "Save changes",
      vct: "Verifiable credential type (VCT)",
      vctPlaceholder: "e.g. https://example.com/vct/employee",
      vctRequired: "Enter a VCT.",
      displayName: "Display name",
      displayNameRequired: "Enter a display name.",
      displayNames: "Display names per language",
      image: "Credential image",
      imageChoose: "Choose file",
      imageRemove: "Remove",
      imageHint:
        "Shown on the credential card in the wallet. PNG, JPEG, GIF, WebP or SVG, up to 512 KB.",
      imageTypeInvalid:
        "The image must be a PNG, JPEG, GIF, WebP or SVG image.",
      imageTooLarge: "The image must be 512 KB or smaller.",
      imagePreviewAlt: "Credential image preview",
      credentialConfigId: "Credential configuration ID",
      credentialConfigRequired: "Enter a credential configuration ID.",
      translationLang: "Language",
      translationLangPlaceholder: "e.g. en",
      addTranslation: "Add translation",
      removeTranslation: "Remove translation",
      subjectType: "Subject type",
      subjectNaturalPerson: "Natural person",
      subjectOrganization: "Organization",
      status: "Status",
      qualified: "Qualified credential",
      attributes: "Attributes",
      rulebookFixed:
        "WE BUILD fixes the attributes and subject of this schema. They cannot be changed here.",
      addAttribute: "Add attribute",
      attributesRequired: "Add at least one attribute.",
      attrKey: "Key",
      attrLabel: "Label",
      attrType: "Type",
      attrRequired: "Required",
      attrTranslations: "Labels per language",
      types: {
        string: "Text",
        integer: "Integer",
        number: "Number",
        boolean: "Boolean",
        date: "Date",
      },
      removeAttribute: "Remove attribute",
      error: "Could not save the schema: {{message}}",
      issuerConfig: "Issuer config (translations)",
      issuerConfigShow: "Show issuer config",
      issuerConfigHide: "Hide issuer config",
      issuerConfigHint:
        "The issuer does not read these translations at runtime. Commit the fragments below to the issuer's config repo (openid4vc-poc-ops) and redeploy for wallets to show the credential and its claims in each language.",
      issuerConfigMetadata:
        "Metadata fragment — merge into credential_configurations_supported in conf/metadata/<instance>.json",
      issuerConfigVct: "VCT document — add as conf/vct/<name>.json",
      issuerConfigImage: "Credential image embedded in the config:",
      issuerConfigError: "Could not load the issuer config.",
    },
    templateForm: {
      createTitle: "New template",
      editTitle: "Edit template",
      create: "Create template",
      save: "Save changes",
      name: "Name",
      nameRequired: "Enter a name.",
      schema: "Schema",
      schemaRequired: "Choose a schema.",
      selectSchema: "Select a schema…",
      validitySeconds: "Validity (seconds)",
      key: "Signing key",
      noKey: "No key (default)",
      status: "Status",
      defaultAttributes: "Default attribute values",
      copyFrom: "Copy {{attribute}} from subject",
      noSource: "No copy — enter a static value",
      sourcePrefill: "Copied from the recipient at issue time",
      error: "Could not save the template: {{message}}",
      statusListRequired:
        "A validity over 24 hours needs a status list to revoke the credential on, and this environment has none. Enter 86400 seconds or less.",
      rulebookStatusListRequired:
        "Rulebook credentials get their validity from the rulebook issuer, and it has no status list to revoke them on in this environment. Rulebook templates cannot be saved until it has one.",
    },
    sources: {
      givenNames: "Recipient · first name",
      lastName: "Recipient · last name",
      fullName: "Recipient · full name",
      preferredName: "Recipient · preferred name",
      email: "Recipient · email",
      phone: "Recipient · phone",
      role: "Recipient · role",
      jobTitle: "Recipient · job title",
      department: "Recipient · department",
      orgName: "Organisation · legal name",
      orgKvkNumber: "Organisation · KVK number",
      orgEuid: "Organisation · EUID",
      orgDigitalAddress: "Organisation · digital address",
    },
    wizard: {
      title: "Issue attestation",
      offerTitle: "Attestation offered",
      next: "Next",
      back: "Back",
      submit: "Issue attestation",
      steps: {
        template: "Template",
        recipient: "Recipient",
        attributes: "Attributes",
      },
      noTemplates: "No templates available. Create a template first.",
      recipientMember: "Member",
      recipientExternal: "External",
      selectMember: "Select a member…",
      externalEmail: "Recipient e-mail",
      externalPlaceholder: "recipient@example.com",
      deliveryMethod: "Delivery",
      deliveryQr: "Show QR code",
      deliveryEmail: "Send by e-mail",
      selectContact: "Select an organization…",
      noContacts: "No organizations in your address book yet.",
      manageContacts: "Add a contact",
      recipientRequired: "Choose a recipient.",
      noAttributes: "This template has no attributes to fill in.",
      attributeRequired: "This attribute is required.",
      identifierTitle: "Identifier (WE BUILD)",
      identifierHint:
        "WE BUILD requires at least one identifier of the organization. The EUID is filled in from the address book.",
      identifierRequired: "Fill in at least one identifier.",
      identifierFields: {
        euid: "EUID",
        lei: "LEI",
        tax: "Tax number",
        other: "Other identifier",
      },
      reviewTemplate: "Template",
      reviewRecipient: "Recipient",
      offerHint:
        "Scan the QR with the recipient's wallet to claim the attestation.",
      offerEmailedHint:
        "A claim link was e-mailed to {{recipient}}. They can also scan this QR to claim it now.",
      offerSentTitle: "Offer sent",
      offerOrgHint:
        "The offer was delivered to the organization over QERDS. An admin there must accept it from their Wallet tab before it enters the organization's wallet.",
      openWallet: "Open wallet",
      txCode: "Transaction code: {{code}}",
      waiting: "Waiting for the recipient to claim…",
      claimedTitle: "Attestation claimed",
      claimedHint: "The recipient has added the attestation to their wallet.",
      done: "Done",
      error: "Could not issue the attestation: {{message}}",
      unknownAttribute:
        "One of the attributes is not part of this template's schema.",
      missingAttribute: "A required attribute is missing.",
      invalidClaims: "The claims do not match the rulebook. {{message}}",
      statusListRequired:
        "This template's validity is over 24 hours, which needs a status list to revoke the credential on, and this environment has none. Set the template's validity to 24 hours or less.",
      rulebookStatusListRequired:
        "The rulebook issuer has no status list to revoke this credential on in this environment, so rulebook credentials cannot be issued until it has one.",
      mandateRequired:
        'An EU-PoA rests on a mandate. Issue it from the mandate under Settings › Mandates, with "Issue as EU-PoA".',
      rulebookClaimsIntro:
        "This template follows a WE BUILD rulebook. Edit the claims as JSON. They start from the rulebook's example and are checked against the rulebook when you issue.",
      rulebookClaimsLabel: "Claims (JSON)",
      rulebookClaimsReset: "Start again from the example",
      claims: {
        invalidJson: "This is not valid JSON.",
        notAnObject: "The claims must be a JSON object.",
      },
    },
  },
  postguard: {
    title: "PostGuard files",
    subtitle:
      "End-to-end encrypted file transfer to recipient e-mail addresses",
    loadError: "Could not load sent files: {{message}}",
    empty: "No files sent yet.",
    fileMeta: "{{size}} · encrypted with PostGuard",
    columns: {
      file: "File",
      recipient: "Recipient",
      sent: "Sent",
      state: "State",
    },
    state: {
      sent: "Sent",
    },
    about: {
      title: "About PostGuard",
      tagline: "Identity-based encryption",
      body: "Files are encrypted so that only a recipient who can prove ownership of the given e-mail address can open them. No account, no shared secret.",
    },
    notReady: {
      title: "PostGuard needs configuration",
      adminBody:
        "Set the encryption key and the API key in the configuration panel before this organization can send encrypted files.",
      memberBody:
        "Ask an organization admin to configure PostGuard before this organization can send encrypted files.",
      deploymentTitle: "PostGuard is not available",
      deploymentBody:
        "PostGuard is not configured on this deployment. Contact your platform administrator.",
    },
    encryptionKey: {
      title: "Encryption key",
      subtitle: "Protects this organization's API key at rest",
      help: "Set an encryption key for this organization. Enter a strong secret or generate one; it is stored wrapped by the deployment key, never in the clear.",
      rotateHelp:
        "Set a new encryption key. The stored API key is re-encrypted automatically.",
      placeholder: "Enter or generate a key",
      generate: "Generate a strong key",
      rotate: "Rotate",
      remove: "Remove",
      set: "Encryption key configured",
      setOn: "Encryption key set {{when}}",
      invalid: "The encryption key must not be empty.",
      error: "Could not save the encryption key: {{message}}",
      notConfiguredMember:
        "No encryption key configured yet. Ask an organization admin to set one.",
    },
    apiKey: {
      title: "Business API key",
      subtitle: "Used to send on behalf of this organization",
      help: "Paste your PostGuard for Business API key. It is stored encrypted and never exposed to the browser.",
      replace: "Replace",
      remove: "Remove",
      invalid: "That is not a valid PostGuard for Business API key.",
      error: "Could not save the API key: {{message}}",
      readyMember: "PostGuard is ready to use.",
      needsEncryptionKey:
        "Set an encryption key above before adding your API key.",
      notConfiguredMember:
        "No API key configured yet. Ask an organization admin to add one.",
    },
    notifications: {
      title: "Recipient notifications",
      subtitle: "Who sends the e-mail that tells recipients a file is waiting",
      postguardTitle: "PostGuard mailing service",
      postguardBody:
        "PostGuard notifies recipients. The sender address comes from this organization's PostGuard for Business account.",
      smtpTitle: "Own SMTP server",
      smtpBody:
        "This organization's own SMTP server sends the notification, with a link to the encrypted file.",
      smtpHint:
        "Configure and enable this organization's SMTP server on the E-mail tab. Without it, sending a file will report that SMTP is not configured.",
      member: "Recipient notifications are delivered by: {{method}}.",
      error: "Could not save the notification settings: {{message}}",
    },
    send: {
      action: "Send encrypted file",
      title: "Send encrypted file",
      subtitle: "Encrypt one or more files to recipient e-mail addresses.",
      submit: "Encrypt & send",
      sending: "Encrypting…",
      fileLabel: "File",
      fileCta: "Choose a file, or click to browse",
      fileHint: "Up to 100 MB",
      fileRequired: "Select at least one file.",
      recipientsLabel: "Recipient e-mail addresses",
      recipientPlaceholder: "finance@example.com",
      addRecipient: "Add another recipient",
      removeRecipient: "Remove recipient",
      recipientsInvalid: "Enter at least one valid e-mail address.",
      expiryLabel: "Expires after",
      expiry: {
        "7d": "7 days",
        "30d": "30 days",
        never: "Never",
      },
      messageLabel: "Message (optional)",
      notify: "Notify recipients by e-mail",
      note: "Recipients receive a link and unlock the files by proving ownership of their e-mail address.",
      noApiKey: "Configure a PostGuard API key for this organization first.",
      notConfigured: "PostGuard is not configured on this deployment.",
      tooLarge: "The upload is too large (max 100 MB).",
      upstream: "PostGuard could not process the request. Please try again.",
      error: "Could not send the file: {{message}}",
    },
  },
} as const;
