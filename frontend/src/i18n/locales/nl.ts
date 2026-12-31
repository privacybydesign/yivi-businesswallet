import type { en } from "./en";

// Widen `en`'s string-literal types to plain `string` while keeping its exact
// shape. Annotating `nl` with this forces it to mirror `en` key-for-key: a
// missing key or a wrong nesting fails `typecheck`, and TypeScript's
// excess-property check on the object literal rejects any extra key. The build
// therefore breaks if `en` and `nl` diverge (issue #69, acceptance criterion 4).
type Translation<T> = {
  [K in keyof T]: T[K] extends string ? string : Translation<T[K]>;
};

export const nl: Translation<typeof en> = {
  common: {
    pages: "Pagina's",
    pageRange: "{{from}}–{{to}} van {{total}}",
    previousPage: "Vorige",
    nextPage: "Volgende",
    cancel: "Annuleren",
    canReview: "Mag beoordelen",
    close: "Sluiten",
    comingSoon: "Binnenkort beschikbaar",
    copy: "Kopiëren",
    copied: "Gekopieerd naar klembord.",
    copyFailed: "Kopiëren naar klembord mislukt.",
    department: "Afdeling",
    edit: "Bewerken",
    jobTitle: "Functie",
    colorScheme: "Weergave",
    colorSchemeName: {
      system: "Auto",
      light: "Licht",
      dark: "Donker",
    },
    language: "Taal",
    languageName: {
      en: "English",
      nl: "Nederlands",
    },
    loading: "Laden…",
    logOut: "Uitloggen",
    name: "Naam",
    orgLogoAlt: "Logo van organisatie",
    phone: "Telefoon",
    role: "Rol",
    save: "Wijzigingen opslaan",
    saveError: "Wijzigingen opslaan mislukt: {{message}}",
    saving: "Opslaan…",
    slug: "Slug",
    todayAt: "Vandaag, {{time}}",
    yesterdayAt: "Gisteren, {{time}}",
  },
  nav: {
    dashboard: "Dashboard",
    members: "Leden",
    identityProofing: "Identiteitsverificatie",
    identityProofingOverview: "Overzicht",
    flows: "Flows",
    reviews: "Beoordelingen",
    reviewsWaiting: "wachtend",
    messagesUnread: "ongelezen",
    developers: "Ontwikkelaars",
    qerds: "Veilige bezorging",
    attestations: "Attestaties",
    verifications: "Controles",
    postguard: "PostGuard-bestanden",
    signing: "Documenten ondertekenen",
    credentialRequests: "Gegevensverzoeken",
    auditLog: "Auditlogboek",
    adminDashboard: "Overzicht",
    allOrganizations: "Organisaties",
    identityReviews: "Identiteitscontroles",
    admin: "Beheer",
    platformAdmin: "Platformbeheerder",
    settings: "Instellingen",
    profile: "Mijn profiel",
    logIn: "Inloggen",
    openMenu: "Menu openen",
    breadcrumb: "Kruimelpad",
  },
  orgSwitcher: {
    label: "Organisatie wisselen",
    select: "Selecteer organisatie",
    allOrganizations: "Alle organisaties",
    manageAll: "Alle organisaties beheren",
    registerWallet: "Business wallet registreren",
    invitations: "Openstaande uitnodigingen",
    empty: "Nog geen organisaties",
  },
  enroll: {
    title: "Business wallet registreren",
    subtitle: "Registreer de wallet van je organisatie met het KVK-nummer.",
    intro:
      "Voer het KVK-nummer en de naam van je organisatie in. De wallet wordt voor dat bedrijf aangemaakt en je wordt eigenaar.",
    kvkNumber: "KVK-nummer",
    kvkPlaceholder: "bijv. 94861412",
    submit: "Registreren",
    consulting: "Registreren…",
    registeredAt: "Wallet geregistreerd voor {{org}}",
    yourRole: "De KVK vermeldt je als: {{role}}",
    continue: "Ga naar {{org}}",
    notRepresentative:
      "De KVK vermeldt je niet als vertegenwoordiger van dit bedrijf, dus je kunt de wallet niet registreren.",
    alreadyRegistered:
      "Dit bedrijf heeft al een business wallet. Vraag een eigenaar om je uit te nodigen.",
    ebwoidMismatch:
      "De identificatiegegevens van de eigenaar (EBWOID) horen bij een ander bedrijf dan dit KVK-nummer.",
    error: "Registreren van de wallet mislukt: {{message}}",
    kind: {
      bestuurder: "Bestuurder",
      gevolmachtigde: "Gevolmachtigde",
      overig: "Vertegenwoordiger",
    },
    authority: {
      sole: "zelfstandig bevoegd",
      jointly: "gezamenlijk bevoegd",
      beperkt: "beperkt bevoegd",
      volledig: "volledig bevoegd",
    },
  },
  myInvitations: {
    title: "Uitnodigingen",
    subtitle: "Organisaties die je hebben uitgenodigd om lid te worden",
    empty: "Je hebt geen openstaande uitnodigingen.",
    loadError: "Uitnodigingen laden mislukt: {{message}}",
    accept: "Accepteren",
    decline: "Weigeren",
    back: "Terug naar uitnodigingen",
    underReview: "In behandeling",
    rejected: "Afgewezen",
  },
  profile: {
    title: "Mijn profiel",
    subtitle: "Je account en profielfoto",
    photo: "Profielfoto",
    photoIntro:
      "Je foto wordt getoond op elke plek waar je in de app voorkomt, zoals ledenlijsten en het auditlogboek. Alleen mensen in jouw organisaties zien hem.",
    photoAlt: "Jouw profielfoto",
    photoChoose: "Foto kiezen",
    photoReplace: "Foto vervangen",
    photoRemove: "Foto verwijderen",
    photoSave: "Foto opslaan",
    photoHint:
      "PNG, JPEG, GIF of WebP, maximaal 8 MB. De foto wordt vierkant uitgesneden, verkleind naar 256 pixels en opnieuw opgeslagen zonder cameragegevens zoals locatie.",
    photoTypeInvalid:
      "De foto moet een PNG, JPEG, GIF of WebP-afbeelding zijn.",
    photoTooLarge: "De foto is groter dan 8 MB.",
    photoEmpty: "Het fotobestand is leeg.",
    photoSaveError: "Foto opslaan mislukt: {{message}}",
    photoRemoveError: "Foto verwijderen mislukt: {{message}}",
    account: "Account",
    email: "E-mail",
    accountHint:
      "Je naam en e-mailadres komen uit de gegevens die je met je wallet hebt vrijgegeven en zijn hier niet te wijzigen.",
  },
  identityReviews: {
    title: "Identiteitscontroles",
    subtitle:
      "Beoordeel pogingen waarbij de vrijgegeven wettelijke naam afwijkt van het opgeslagen profiel.",
    empty: "Er staan geen identiteitscontroles open.",
    loadError: "Identiteitscontroles laden mislukt: {{message}}",
    approve: "Goedkeuren",
    reject: "Afwijzen",
    approved: "Identiteit goedgekeurd",
    rejected: "Identiteit afgewezen",
    columns: {
      person: "Persoon",
      organization: "Organisatie",
      nameChange: "Opgeslagen → vrijgegeven",
      requested: "Aangevraagd",
      actions: "Acties",
    },
  },
  disclosure: {
    openWallet: "Open je wallet",
    scanHint: "Scan de QR-code met je wallet, of open deze op dit apparaat.",
    expired: "Deze QR-code is verlopen.",
    refresh: "Nieuwe QR-code tonen",
  },
  claim: {
    issuedBy: "Uitgegeven door {{org}}",
    scanHint:
      "Scan de QR-code met je wallet, of open deze op dit apparaat, om dit credential te claimen.",
    openWallet: "Open wallet",
    txCode: "Transactiecode: {{code}}",
    waiting: "Wachten tot je het credential claimt…",
    claimedTitle: "Credential geclaimd",
    claimedHint: "Dit credential is aan je wallet toegevoegd.",
    notFoundTitle: "Credential niet gevonden",
    notFoundHint: "Deze claimlink is ongeldig of verlopen.",
    unavailableTitle: "Credential niet beschikbaar",
    unavailableHint:
      "De organisatie heeft dit aanbod ingetrokken, dus het kan niet meer worden geclaimd. Neem contact met hen op als je een credential verwachtte.",
    errorTitle: "Er is iets misgegaan",
    errorHint: "Dit credential kon niet worden geladen. Probeer het opnieuw.",
  },
  landing: {
    headline: "De digitale wallet voor je organisatie.",
    subhead:
      "Met Yivi Business Wallet bewijst je organisatie wie ze is, geeft ze credentials uit en wisselt ze juridisch bindende documenten uit — allemaal met privacy by design.",
    features: {
      passwordless: {
        title: "Wachtwoordloos inloggen",
        body: "Log in met je EU Digital Identity-wallet — geen wachtwoorden, geen gedeelde geheimen.",
      },
      verified: {
        title: "KVK-geverifieerde organisaties",
        body: "Elke business wallet wordt gecontroleerd bij de Kamer van Koophandel.",
      },
      delivery: {
        title: "Veilige, juridische bezorging",
        body: "Verstuur juridisch bindende aangetekende berichten en end-to-end versleutelde bestanden.",
      },
      attestations: {
        title: "Verifieerbare attestaties",
        body: "Geef credentials uit en beheer ze voor je leden en partners.",
      },
    },
  },
  login: {
    title: "Inloggen",
    subtitle:
      "Gebruik je EU Digital Identity-wallet om in te loggen bij de business wallet.",
    completing: "Inloggen afronden…",
    notCompleted: "Inloggen is niet voltooid. Probeer het opnieuw.",
    credentialRejected:
      "Dit credential kan niet worden gebruikt om in te loggen.",
    failed: "Inloggen kon niet worden voltooid. Probeer het opnieuw.",
    notRegistered: "Dit e-mailadres is nog niet geregistreerd.",
    notRegisteredHint:
      "Registreer een nieuwe business wallet, of vraag je Business Wallet-beheerder om je uit te nodigen.",
    notRegisteredAction: "Een bedrijf registreren",
    sharesEmail: "Bij het inloggen deel je alleen je e-mailadres.",
    registerLink: "Nieuw bedrijf registreren? Registreer hier",
  },
  verifications: {
    title: "Controles",
    subtitle:
      "Vraag een business wallet om een attestatie te tonen en controleer die tegen je eigen registratie.",
    loadError: "Controles konden niet worden geladen: {{message}}",
    start: {
      title: "Controle uitvoeren",
      template: "Sjabloon",
      claims: "Gegevens",
      purpose: "Doel",
      button: "Start controle",
      noTemplates:
        "Nog geen controlesjablonen. Vraag een beheerder er een toe te voegen.",
      noTemplatesAdmin:
        "Nog geen controlesjablonen. Voeg er een toe met de knop hierboven.",
    },
    session: {
      scanHint:
        "Laat de houder deze QR scannen met de telefoon, of stuur de link. De business wallet van de houder opent en daar kiest de houder wat er wordt gedeeld.",
      copyLink: "Kopieer link",
      copyWalletLink: "Kopieer wallet-link",
      waiting: "Wachten op de houder…",
      newCheck: "Nieuwe controle",
      expiredHint:
        "Dit verzoek is verlopen voordat de houder antwoordde. Start een nieuwe controle.",
    },
    status: {
      pending: "Wachten",
      completed: "Beantwoord",
      expired: "Verlopen",
    },
    result: {
      valid: "Geldig",
      invalid: "Niet geldig",
      checks: "Controles",
      disclosed: "Gedeelde gegevens",
      passed: "In orde",
      failed: "Niet in orde",
    },
    checks: {
      verified: "Handtekening en uitgever geverifieerd",
      notExpired: "Niet verlopen",
      issuedHere: "Uitgegeven door deze organisatie",
      notRevoked: "Niet ingetrokken",
    },
    history: {
      title: "Geschiedenis",
      when: "Wanneer",
      template: "Sjabloon",
      status: "Status",
      result: "Resultaat",
      actions: "Acties",
      view: "Bekijk",
      empty: "Nog geen controles.",
    },
    templates: {
      title: "Controlesjablonen",
      new: "Nieuw sjabloon",
      empty: "Nog geen controlesjablonen.",
      delete: "Sjabloon verwijderen",
      confirmDelete:
        'Sjabloon "{{name}}" verwijderen? Controles die ermee zijn uitgevoerd behouden hun resultaat.',
    },
    templateForm: {
      title: "Nieuw controlesjabloon",
      name: "Naam",
      nameRequired: "Een naam is verplicht.",
      vct: "Attestatietype (vct)",
      vctRequired: "Een attestatietype is verplicht.",
      claims: "Op te vragen gegevens",
      claimsRequired: "Vul minstens één gegeven in.",
      claimsHint:
        "Namen van de gegevens zoals het schema van de attestatie ze vastlegt, gescheiden door komma's.",
      schemaClaims: "Dit schema bevat: {{claims}}",
      useSchemaClaims: "Alles gebruiken",
      purpose: "Doel dat de houder te zien krijgt",
      create: "Sjabloon aanmaken",
    },
  },
  openid4vp: {
    title: "Organisatiegegevens delen",
    starting: "Verzoek voorbereiden…",
    requestedBy:
      "{{verifier}} vraagt een van je organisaties om gegevens te delen.",
    pickOrg: "Kies de organisatie die antwoordt",
    noOrgs: "Je bent geen lid van een organisatie die kan antwoorden.",
    selecting: "Antwoord versturen…",
    minimisationHint:
      "Alleen de gegevens waar de verifieerder om vraagt worden gedeeld, en pas na goedkeuring.",
    completedTitle: "Antwoord verstuurd",
    completedHint:
      "{{verifier}} heeft de presentatie van je organisatie ontvangen.",
    completedDoneHint: "Dit verzoek is beantwoord.",
    returnToVerifier: "Terug naar {{verifier}}",
    awaitingTitle: "Wacht op goedkeuring",
    awaitingHint:
      "Het antwoord wordt verstuurd zodra het binnen de organisatie is goedgekeurd.",
    deniedTitle: "Verzoek afgewezen",
    deniedHint: "Dit verzoek is niet ingewilligd.",
    expiredTitle: "Dit verzoek is verlopen",
    expiredHint: "Vraag de verifieerder om een nieuw verzoek te starten.",
    invalidTitle: "Dit verzoek kan niet worden verwerkt",
    startErrors: {
      invalidInvocation:
        "De link waarmee je hier kwam mist de parameters die een verifieerder moet meegeven.",
      invalidRequest:
        "Het verzoek van de verifieerder is ongeldig of gebruikt een niet-ondersteunde vorm.",
      invalidRequestUriMethod:
        "De verifieerder vraagt om een niet-ondersteunde manier om het verzoek op te halen.",
      invalidRequestObject:
        "Het verzoek van de verifieerder kon niet worden gevalideerd.",
      requestUriUnreachable:
        "Het verzoek van de verifieerder kon niet worden opgehaald.",
      validationUnavailable:
        "Deze wallet kan verzoeken van verifieerders nog niet valideren.",
      failed: "Er ging iets mis. Probeer het opnieuw.",
    },
    errors: {
      otherSession: {
        title: "Verzoek hoort bij een andere sessie",
        hint: "Dit verzoek is gestart door een andere ingelogde gebruiker.",
      },
      alreadyHandled: {
        title: "Verzoek al afgehandeld",
        hint: "Dit verzoek is al beantwoord of is verlopen.",
      },
      notFound: {
        title: "Verzoek niet gevonden",
        hint: "Deze link is niet geldig of het verzoek is verlopen.",
      },
      noMatchingCredential: {
        title: "Geen passend credential",
        hint: "Deze organisatie heeft geen credential dat aan het verzoek van de verifieerder voldoet.",
      },
      presentationFailed: {
        title: "Antwoord kon niet worden verstuurd",
        hint: "De presentatie kon niet bij de verifieerder worden afgeleverd. Vraag de verifieerder om een nieuw verzoek te starten.",
      },
      failed: {
        title: "Er ging iets mis",
        hint: "Het verzoek kon niet worden geladen. Probeer het opnieuw.",
      },
    },
  },
  register: {
    title: "Business wallet registreren",
    subtitle: "Nieuw hier? Registreer je bedrijf — nog geen account nodig.",
    intro:
      "Voer het KVK-nummer en de naam van je organisatie in. Je bevestigt je identiteit met je wallet, en we maken de wallet aan en loggen je in als eigenaar.",
    kvkNumber: "KVK-nummer",
    kvkPlaceholder: "bijv. 94861412",
    companyName: "Bedrijfsnaam",
    companyNamePlaceholder: "bijv. Yivi B.V.",
    companyNameHint:
      "De naam waaronder je bedrijf bij de KVK staat ingeschreven.",
    companyNameRequired: "Vul de naam van je bedrijf in, maximaal 200 tekens.",
    unknownKvk:
      "Dit KVK-nummer is niet geaccepteerd. Controleer of het de 8 cijfers van het KVK-nummer van je bedrijf zijn.",
    startsInTestMode:
      "Je wallet start in testmodus. Yivi zet hem op live zodra je bedrijf is bevestigd.",
    slug: "Wallet-handle (slug)",
    slugPlaceholder: "bijv. yivi",
    slugHint:
      "Wordt gebruikt in de URL. Kleine letters, cijfers en koppeltekens.",
    slugTaken: "Die handle is al in gebruik. Kies een andere.",
    slugInvalid:
      "Ongeldige handle. Gebruik alleen kleine letters, cijfers en koppeltekens.",
    continue: "Doorgaan",
    steps: {
      kvk: "KVK registreren",
      identity: "Identiteit bewijzen",
      onboard: "Wallet instellen",
    },
    identityTitle: "Bewijs je identiteit",
    identityIntro:
      "Bevestig je identiteit met je EU Digital Identity-wallet. Dit is precies wat je deelt:",
    disclosure: {
      identityLabel: "Paspoort, identiteitskaart of verblijfsvergunning",
      identityDetail:
        "Bevestigt je naam, geboortedatum en nationaliteit, zodat bekend is wie dit bedrijf heeft geregistreerd.",
      emailLabel: "E-mailadres",
      emailDetail: "Wordt het adres waarmee je inlogt.",
      phoneLabel: "Telefoonnummer",
      phoneDetail: "Wordt toegevoegd aan je geverifieerde profiel.",
    },
    disclosureFootnote:
      "Er wordt niets opgeslagen behalve wat nodig is om je wallet aan te maken en vast te leggen wie hem heeft geregistreerd.",
    onboardTitle: "Je wallet instellen",
    registering: "Je wallet aanmaken…",
    registeredAt: "Wallet geregistreerd voor {{org}}",
    yourRole: "De KVK vermeldt je als: {{role}}",
    enter: "Doorgaan naar {{org}}",
    notRepresentative:
      "De KVK vermeldt je niet als vertegenwoordiger van dit bedrijf, dus je kunt de wallet niet registreren.",
    alreadyRegistered:
      "Dit bedrijf heeft al een business wallet. Vraag een eigenaar om je uit te nodigen.",
    ebwoidMismatch:
      "De identificatiegegevens van de eigenaar (EBWOID) horen bij een ander bedrijf dan dit KVK-nummer.",
    error: "Registratie kon niet worden voltooid. Probeer het opnieuw.",
    back: "Terug",
    haveAccount: "Heb je al een account? Inloggen",
  },
  inviteAccept: {
    title: "Je bent uitgenodigd",
    invitedTo: "Je bent uitgenodigd om lid te worden van {{org}}.",
    invitedAs: "Uitgenodigd als {{name}}",
    forEmail: "Voor {{email}}",
    expires: "Verloopt {{date}}",
    accept: "Uitnodiging accepteren",
    join: "Word lid van {{org}}",
    invitedIntro: "Je bent uitgenodigd om lid te worden van:",
    decline: "Weigeren",
    scanPrompt:
      "Scan met je wallet om je identiteit te bevestigen en lid te worden van {{org}}.",
    accepting: "Lid worden van {{org}}…",
    declining: "Weigeren…",
    accepted: "Welkom bij {{org}}",
    acceptedHint: "Je lidmaatschap is actief.",
    pendingReview: "Je identiteit moet worden gecontroleerd",
    pendingReviewHint:
      "Een beheerder bevestigt je gegevens voordat je lid wordt. Je kunt deze pagina sluiten.",
    declined: "Uitnodiging geweigerd",
    declinedHint: "Je kunt deze pagina sluiten.",
    goToApp: "Doorgaan",
    retry: "Opnieuw proberen",
    loading: "Uitnodiging laden…",
    errors: {
      notFound: {
        title: "Uitnodiging niet gevonden",
        body: "Deze uitnodigingslink is ongeldig.",
      },
      expired: {
        title: "Uitnodiging verlopen",
        body: "Deze uitnodiging is verlopen. Vraag de organisatie om een nieuwe te sturen.",
      },
      nameMismatch: {
        title: "Naam komt niet overeen",
        body: "De naam op je credential komt niet overeen met de uitnodiging. Vraag de organisatie om deze opnieuw te sturen met je juiste naam.",
      },
      emailMismatch: {
        title: "Ander e-mailadres",
        body: "Deze uitnodiging is naar een ander e-mailadres gestuurd.",
      },
      alreadyMember: {
        title: "Al lid",
        body: "Je bent al lid van deze organisatie.",
      },
      identityRejected: {
        title: "Identiteit niet goedgekeurd",
        body: "Een beheerder kon je identiteit voor deze uitnodiging niet verifiëren. Neem contact op met de organisatie.",
      },
      disclosureFailed: {
        title: "Identiteit niet bevestigd",
        body: "Het bevestigen van je identiteit is niet voltooid. Probeer het opnieuw.",
      },
      failed: {
        title: "Er is iets misgegaan",
        body: "Er is iets misgegaan. Probeer het opnieuw.",
      },
    },
  },
  reidentify: {
    loading: "Je heridentificatie wordt geopend…",
    title: "Bevestig je identiteit opnieuw",
    intro:
      "{{org}} vraagt leden om hun identiteit af en toe opnieuw te bewijzen. Scan de code met je wallet om te bevestigen dat jij het nog bent.",
    forEmail: "Voor {{email}}",
    start: "Mijn identiteit bevestigen",
    scanPrompt:
      "Scan deze code met je wallet om je identiteit voor {{org}} te bevestigen.",
    done: "Je identiteit is bevestigd",
    doneHint:
      "{{org}} heeft de bevestiging vastgelegd. Je kunt deze pagina sluiten of naar de wallet gaan.",
    goToApp: "Naar de wallet",
    retry: "Opnieuw proberen",
    errors: {
      linkTitle: "Deze link werkt niet meer",
      linkBody:
        "Heridentificatielinks verlopen, en een nieuwere link vervangt een oudere. Vraag een beheerder van de organisatie om een nieuwe link, of start het vanuit de wallet.",
      emailTitle: "Die wallet is niet dit lid",
      emailBody:
        "Het e-mailadres in de credential die je hebt gedeeld is niet het adres waarnaar deze link is verstuurd. Gebruik de wallet met dat adres.",
      nameTitle: "De naam komt niet overeen",
      nameBody:
        "De naam op de credential die je hebt gedeeld wijkt af van de naam die deze organisatie heeft vastgelegd. Neem contact op met een beheerder van de organisatie.",
      staleTitle: "Deze credential is te oud",
      staleBody:
        "Deze organisatie accepteert alleen een recent verkregen identiteitscredential. Haal een nieuwe op bij de uitgever in je wallet en open deze link daarna opnieuw.",
      genericTitle: "Je identiteit bevestigen mislukt",
      genericBody: "{{message}}",
    },
    banner: {
      requested:
        "{{org}} heeft je gevraagd je identiteit opnieuw te bevestigen.",
      dueSoon: "Je identiteitsbevestiging voor {{org}} verloopt op {{date}}.",
      overdue:
        "Je identiteitsbevestiging voor {{org}} is verlopen op {{date}}.",
      overdueNoDate: "Je identiteitsbevestiging voor {{org}} is verlopen.",
      action: "Mijn identiteit bevestigen",
      error: "Heridentificatie starten mislukt: {{message}}",
    },
  },
  identityProofing: {
    title: "Identiteitsverificatie",
    pause: {
      pausedTitle: "Identiteitsverificatie is gepauzeerd",
      byPlatform:
        "De platformbeheerder heeft identiteitsverificatie voor deze organisatie gepauzeerd. Neem contact met hen op om het te hervatten.",
      whatStops:
        "Zolang het gepauzeerd is, start er niets nieuws: geen verzoeken, geen API-aanroepen en geen gehoste links. Sessies die op beoordeling wachten worden afgewezen, met het verzoek het later opnieuw te proberen. Sessies die al lopen worden afgerond en hun webhooks gaan nog uit.",
      platformColumn: "Identiteitsverificatie",
      active: "Actief",
      unknown: "Onbekend",
      pausedByPlatform: "Gepauzeerd door {{name}}",
      pausedByPlatformAdmin: "Gepauzeerd door een platformbeheerder",
      platformConfirmTitle: "Identiteitsverificatie pauzeren voor {{name}}?",
      byPlatformAdmin:
        "{{name}}, platformbeheerder, heeft identiteitsverificatie voor deze organisatie gepauzeerd. Neem contact op om het te hervatten.",
      platformPause: "Pauzeren",
      platformResume: "Hervatten",
    },
    overview: {
      apiDocs: "API-documentatie",
      title: "Overzicht",
      subtitle: "Wat jouw aandacht vraagt, en op wie je wacht.",
      decision: {
        title: "Wacht op jouw besluit",
        open: "Beoordelingen openen",
        empty:
          "Niets te beoordelen. Als een controle zelf niet kan beslissen, staat die hier.",
      },
      waiting: {
        title: "Wacht op de persoon",
        hint: "Verstuurd, maar nog niet afgerond.",
        empty: "Geen enkele controle wacht op een persoon.",
        forAdmin: "Wacht op een beheerder",
      },
      finished: {
        title: "Recent afgerond",
        empty:
          "Nog geen controle afgerond. Geverifieerde, mislukte en verlopen controles staan hier.",
      },
      allPeople: "Alle personen",
      summary_one:
        "Laatste 30 dagen: {{count}} controle verstuurd, {{verified}} geverifieerd, {{failed}} mislukt.",
      summary_other:
        "Laatste 30 dagen: {{count}} controles verstuurd, {{verified}} geverifieerd, {{failed}} mislukt.",
      webhookAlertNoAnswer_one:
        "Het webhook-endpoint antwoordt niet sinds {{since}}. {{count}} resultaat wacht op een nieuwe poging.",
      webhookAlertNoAnswer_other:
        "Het webhook-endpoint antwoordt niet sinds {{since}}. {{count}} resultaten wachten op een nieuwe poging.",
      webhookAlert_one:
        "Het webhook-endpoint geeft {{code}} sinds {{since}}. {{count}} resultaat wacht op een nieuwe poging.",
      webhookAlert_other:
        "Het webhook-endpoint geeft {{code}} sinds {{since}}. {{count}} resultaten wachten op een nieuwe poging.",
      webhookAlertLink: "Webhook openen",
    },
    requests: {
      empty: "Nog geen verzoeken.",
      subject: "Persoon",
      noName: "Geen naam opgegeven",
      atLeast: "{{count}}+",
      flow: "Flow",
      requestedBy: "Aangevraagd door",
      assurance: "Betrouwbaarheid",
      verifiedAs: "Geverifieerd als {{name}}",
    },
    methods: {
      idemApp: "Idem-app",
      yiviApp: "Yivi-app",
      browser: "Browser",
    },
    status: {
      pending: "Link verstuurd",
      inProgress: "Bezig",
      approved: "Geverifieerd",
      rejected: "Mislukt",
      needsReview: "Wordt beoordeeld",
      expired: "Verlopen",
      cancelled: "Geannuleerd",
    },
    rejectionReasons: {
      documentTypeNotAccepted: "documenttype niet toegestaan in de flow",
      documentCountryNotAccepted:
        "land van uitgifte niet toegestaan in de flow",
      faceStepNotCompleted: "gezichtsverificatie niet afgerond",
      faceNoMatch: "gezicht komt niet overeen met het document",
      ageNotDisclosed:
        "de Yivi-app heeft niet gedeeld of de persoon oud genoeg is",
      livenessFailed: "levendheidscontrole mislukt",
      docTampered: "chipgegevens van het document zijn gemanipuleerd",
      chipCloneDetected: "gekloonde documentchip gedetecteerd",
      docExpired: "document verlopen",
      docNotAuthentic: "het gefotografeerde document is niet echt",
      docFieldsInvalid: "de gedrukte gegevens van het document zijn afgekeurd",
      docScanFailed:
        "de foto van het document is niet gelukt, ook niet na alle pogingen",
      documentMismatch:
        "het gefotografeerde document is niet het gelezen document",
      assuranceNotMet: "onder het vereiste betrouwbaarheidsniveau van de flow",
      assuranceNotMetReached:
        "onder het vereiste niveau van de flow: die vraagt eIDAS {{required}}, deze controle haalde eIDAS {{reached}}",
      assuranceNotMetNone:
        "onder het vereiste niveau van de flow: die vraagt eIDAS {{required}}, deze controle haalde geen eIDAS-niveau",
      manualReviewRejected: "geweigerd door een beoordelaar",
      reviewNotHolder:
        "een beoordelaar vond dat wat is aangeleverd van iemand anders is",
      reviewAltered:
        "een beoordelaar vond dat wat is aangeleverd bewerkt lijkt",
      reviewLapsed: "niet op tijd beoordeeld",
      legalRetention:
        "de organisatie moet deze gegevens volgens de wet bewaren",
      orgPaused:
        "identiteitsverificatie werd gepauzeerd terwijl de sessie op beoordeling wachtte; probeer het later opnieuw",
      employmentNotProvided:
        "er is na de identiteitscontrole niet op tijd een Verzekeringsbericht toegevoegd",
      identityMismatch:
        "een andere persoon: de naam of geboortedatum op het document is niet die waarvoor het verzoek was",
      unknown: "de controle is niet geslaagd ({{code}})",
      evidenceNotAsRequested:
        "een beoordelaar vond dat wat is aangeleverd niet is wat gevraagd was",
    },
    errors: {
      noEncryptionKey:
        "Deze server heeft geen versleutelingssleutel voor identiteitsverificatie. Vraag je beheerder IDENTITY_PROOFING_ENCRYPTION_KEY in te stellen.",
      flowNotFound: "Die flow bestaat niet meer. Kies een andere.",
      flowNotCompletable:
        "Die flow legt het gezicht vast in een browser, en daar kan de persoon nog niet bij. Kies een flow die in de app werkt.",
      flowNotAllowed:
        "Die flow is niet meer beschikbaar voor leden. Kies een andere.",
      memberNotFound: "Die persoon is geen lid van deze organisatie.",
      noDefaultFlow:
        "Je organisatie heeft geen standaardflow. Kies een flow, of stel een standaard in op de pagina Flows.",
      proofingPaused:
        "Identiteitsverificatie is gepauzeerd voor deze organisatie.",
      apiKeyNotFound: "Dat API-token bestaat niet meer.",
      apiKeyNotRevealable:
        "Dit token is gemaakt voordat tokens opnieuw getoond konden worden. Maak een nieuw token aan.",
      sessionNotFound: "Die sessie bestaat niet meer.",
      notUnderReview:
        "Deze sessie wacht niet meer op beoordeling: misschien heeft iemand haar al beoordeeld.",
      ownReview:
        "Je hebt deze controle zelf verstuurd, of ze gaat over jou, dus een andere beoordelaar beslist erover.",
      addressNotUnderReview:
        "Dit adres wacht niet meer op beoordeling: misschien heeft iemand het al beoordeeld.",
      referencePhotoRequired:
        "Deze flow vergelijkt het gezicht met je eigen foto van de persoon, die alleen via de API kan worden meegestuurd. Kies een andere flow.",
      organizationNotFound: "Die organisatie bestaat niet.",
      webhookNotFound:
        "Het webhook-endpoint bestaat niet meer: misschien heeft iemand het verwijderd. Laad de pagina opnieuw.",
      linkStarted: "Deze controle is al ergens anders geopend. Ga daar verder.",
      sessionOver: "Deze sessie is afgelopen. Start een nieuwe.",
      yiviElsewhere:
        "Deze controle is al open in een andere browser. Ga daar verder, of vraag om een nieuwe link.",
      deviceActive:
        "De Idem-app heeft deze sessie nog open: ga daar verder, of sluit hem eerst.",
      appFinished:
        "De Idem-app heeft zijn deel al gedaan: ga verder op deze pagina.",
      hostedDisabled:
        "De gehoste pagina van deze flow staat uit. Zet hem aan onder Gehoste pagina bij de flow, of verstuur het verzoek op een andere manier.",
      redirectNotAllowed:
        "Deze pagina staat niet op een van je terugstuur-origins. Voeg eerst de origin toe onder Instellingen › Gegevens en privacy.",
      redirectOriginInUse:
        "De terugkeerpagina van een flow staat op een origin die je verwijdert. Wijzig eerst de terugkeerpagina op het tabblad Gehoste pagina van die flow.",
      dataRequestFlow:
        "Mijn gegevens inzien en Mijn gegevens verwijderen zijn vaste flows van de wallet: ze kunnen niet worden gewijzigd.",
      diplomasNeedPage:
        "Deze flow vraagt om diploma's, die worden geüpload op de pagina waar de controle loopt. Toon hem op dit scherm of stuur een gehoste link.",
      diplomasClosed:
        "Diploma's kunnen alleen kort na de identiteitscontrole worden toegevoegd.",
      diplomasNotAsked: "Deze controle vraagt niet om diploma's.",
      addressNeedsPage:
        "Deze flow vraagt om het adres, dat wordt ingevuld op de pagina waar de controle loopt. Toon hem op dit scherm of stuur een gehoste link.",
      addressClosed:
        "Het adres kan maar één keer worden ingevuld, kort na de identiteitscontrole.",
      addressNotAsked: "Deze controle vraagt niet om een adres.",
      addressNotFound:
        "Dit adres staat niet in de Nederlandse adresregistratie. Controleer postcode, huisnummer en straat.",
      documentScanNeedsPage:
        "Deze flow fotografeert het document, wat gebeurt op de pagina waar de controle loopt. Toon hem op dit scherm of stuur een gehoste link.",
      documentScanFailed:
        "De foto's van het document zijn niet bruikbaar. Probeer het opnieuw.",
      documentScanMismatch:
        "Deze foto's horen bij een andere controle. Fotografeer het document opnieuw.",
      documentScanUnavailable:
        "De scanservice kon het resultaat van deze scan niet doorgeven. Fotografeer het document opnieuw.",
      documentScanDone: "Het document is al gefotografeerd.",
      documentScanPending:
        "Fotografeer eerst het document en deel daarna je gegevens vanuit de Yivi-app.",
      noDocumentScanner:
        "Deze server mist de scandienst van deze flow. Vraag je beheerder CM.com ID Scan (ID_SCAN_KEY_ID en ID_SCAN_SECRET) of Regula DocReader (REGULA_DOCREADER_URL) in te stellen.",
      employmentNeedsPage:
        "Deze flow vraagt om het Verzekeringsbericht van UWV, dat wordt geüpload op de pagina waar de controle loopt. Toon hem op dit scherm of stuur een gehoste link.",
      employmentClosed:
        "Het Verzekeringsbericht kan maar één keer worden geüpload, kort na de identiteitscontrole.",
      employmentNotAsked:
        "Deze controle vraagt niet om een Verzekeringsbericht.",
      noEmploymentChecker:
        "Deze server controleert geen Verzekeringsbericht. Vraag je beheerder EMPLOYMENT_VALIDATOR_PROVIDER in te stellen.",
      noDiplomaChecker:
        "Deze server controleert geen diploma's. Vraag je beheerder DIPLOMA_VALIDATOR_PROVIDER in te stellen.",
      flowNoIdentity:
        "Een flow voor gegevensverzoeken moet naam en geboortedatum uitlezen: daarmee worden de sessies van de persoon gevonden.",
      dataFlowForMember:
        "Een flow voor gegevensverzoeken is voor externe personen. Haal hem eerst uit de flows voor leden.",
      exportUnavailable: "Deze gegevens kunnen niet meer worden gedownload.",
      reasonsMissing:
        "Elk onderdeel dat deze flow verzamelt heeft een reden nodig in elke taal die de gehoste pagina aanbiedt. Vul ze eerst in op het tabblad Controle.",
      mandateWithdrawn:
        "Je mandaat voor deze organisatie is niet meer actief, daarom zijn de beheerinstellingen voor jou gesloten. Een wettelijk vertegenwoordiger kan je een nieuw mandaat geven.",
      legalRetention:
        "Een sessie die je volgens de wet moet bewaren kan nog niet verwijderd worden. Vink die uit.",
      tooLarge: "Het bestand is te groot.",
      sealCheckUnavailable:
        "Het zegel op het bestand kan nu niet worden gecontroleerd. Probeer het over een paar minuten opnieuw.",
      sealUnchecked:
        "Een document van deze stap heeft een zegel dat nooit is gecontroleerd. Controleer het zegel opnieuw voordat je het accepteert.",
      generic: "Er ging iets mis. Probeer het opnieuw.",
    },
    address: {
      overview: {
        label: "Adres",
        detail: "Je postadres, dat je na de controle zelf invult",
        detailYivi: "Je woonadres uit de BRP, dat de Yivi-app deelt",
      },
      identityDone: "Je identiteit is geverifieerd.",
      heading: "Vul nu je adres in",
      intro:
        "Vul het adres in waar je woont. In Nederland vullen je postcode en huisnummer de straat en plaats in uit de Nederlandse adresregistratie. Het wordt bij je geverifieerde identiteit bewaard.",
      lookup: {
        choose: "Welk van deze adressen is van jou?",
        none: "Deze postcode en dit huisnummer staan niet in de Nederlandse adresregistratie. Controleer ze.",
        unavailable:
          "Je adres kan nu niet worden opgezocht. Vul straat en plaats zelf in.",
      },
      netherlands: "Nederland",
      fields: {
        street: "Straat",
        houseNumber: "Huisnummer",
        postalCode: "Postcode",
        city: "Plaats",
        country: "Land",
      },
      required: "Vul dit in.",
      save: "Adres opslaan",
      closed: "De tijd om je adres in te vullen is voorbij.",
      continue: "Verder",
    },
    diplomas: {
      overview: {
        label: "Diploma's",
        detail:
          "Je diploma-uittreksels van DUO, die je na de controle uploadt. We controleren de handtekening van DUO en of ze op jouw naam en geboortedatum staan.",
      },
      how: {
        login: "Log in bij Mijn DUO met DigiD.",
        openDuo: "Open Mijn DUO",
        download:
          "Download bij ‘Mijn diploma's’ het uittreksel van elk diploma als pdf.",
      },
      level: "niveau {{level}}",
      reasons: {
        notADiploma:
          "Dit is geen diploma-uittreksel van DUO. Download de originele pdf via Mijn DUO.",
        signatureInvalid:
          "De handtekening van DUO klopt niet: het bestand is gewijzigd of niet door DUO gemaakt. Download de originele pdf opnieuw.",
        holderMismatch: "Dit diploma staat niet op jouw naam en geboortedatum.",
        duplicate: "Dit diploma is al toegevoegd.",
      },
    },
    employment: {
      overview: {
        label: "Verzekeringsbericht",
        detail:
          "Je Verzekeringsbericht van UWV, dat je na de controle uploadt. We controleren het zegel van UWV en of het op jouw naam en geboortedatum staat.",
      },
      how: {
        login: "Log in bij Mijn UWV met DigiD.",
        openUwv: "Open Mijn UWV",
        download:
          "Open bij ‘Persoonlijke gegevens’ je ‘Arbeidsverleden’ en download het als pdf.",
      },
      kept: "Verzekeringsbericht van {{date}} geaccepteerd",
      keptChecks:
        "Het zegel van UWV is geldig, het bestand is niet gewijzigd en het staat op jouw naam.",
      noRelations: "Er staat geen huidig dienstverband in.",
      period: "sinds {{from}}, laatst aangegeven {{to}}",
      benefit: "(uitkering)",
      otherIncome: "(ander inkomen)",
      review:
        "Er staat geen huidige baan in. De organisatie beoordeelt je Verzekeringsbericht. Je identiteitscontrole blijft geverifieerd.",
      reviewBenefit:
        "Er staat een lopende uitkering in. De organisatie beoordeelt je Verzekeringsbericht. Je identiteitscontrole blijft geverifieerd.",
      reviewOtherIncome:
        "Er staat ander lopend inkomen in, betaald zonder gewerkte uren. De organisatie beoordeelt je Verzekeringsbericht. Je identiteitscontrole blijft geverifieerd.",
      reasons: {
        notAStatement:
          "Dit is geen Verzekeringsbericht van UWV. Download het via Mijn UWV.",
        signatureInvalid:
          "Het zegel van UWV klopt niet: het bestand is gewijzigd of niet door UWV gemaakt. Download het opnieuw en upload het originele bestand.",
        holderMismatch:
          "Dit Verzekeringsbericht staat op naam van iemand anders.",
        stale:
          "Dit Verzekeringsbericht is ouder dan 30 dagen. Download een nieuw exemplaar.",
        duplicate: "Er is al een Verzekeringsbericht toegevoegd.",
      },
    },
    documents: {
      identityDone: "Je identiteit is geverifieerd.",
      heading: "Voeg nu je documenten toe",
      intro:
        "Upload de documenten hieronder als pdf, als je wilt allemaal tegelijk. We controleren wie elk document heeft uitgegeven en of het op jouw naam staat.",
      kinds: {
        diplomas: "Diploma-uittreksel van DUO",
        employment: "Verzekeringsbericht van UWV",
      },
      needed: "Nog nodig",
      added: "Toegevoegd",
      choose: "Pdf's kiezen",
      chooseAnother: "Nog een pdf toevoegen",
      checking: "Bezig met controleren…",
      unchanged:
        "Upload elke pdf precies zoals je hem downloadde. Een scan, een foto of een opnieuw afgedrukte pdf werkt niet.",
      closed: "De tijd om documenten toe te voegen is voorbij.",
      continue: "Verder",
      needAll: "Voeg elk document hierboven toe om verder te gaan.",
      verdictsAnnounced: "Geaccepteerd: {{accepted}}. Geweigerd: {{refused}}.",
      sealPending_one:
        "We hebben {{count}} document ontvangen, maar konden het zegel nu niet controleren. Een beoordelaar controleert het later. Je hoeft niets te doen.",
      sealPending_other:
        "We hebben {{count}} documenten ontvangen, maar konden de zegels nu niet controleren. Een beoordelaar controleert ze later. Je hoeft niets te doen.",
      reasons: {
        notSupported:
          "Dit is geen document dat we kunnen controleren. Upload de originele pdf, zoals je hem downloadde.",
        notAsked: "Dit document wordt hier niet gevraagd.",
        tooMany:
          "Je hebt het maximale aantal diploma's voor een controle toegevoegd.",
        checkFailed:
          "We konden dit bestand nu niet controleren. Upload dit bestand opnieuw.",
      },
    },
    flows: {
      eidas: "eIDAS {{level}}",
      noAssurance: "Geen minimumniveau",
    },
    send: {
      brand: "Merk",
      brandOrg: "Je eigen huisstijl",
      brandFlow: "Merk van de flow: {{name}}",
      brandHint: "De naam, het logo en de kleuren die de persoon ziet.",
      title: "Een persoon verifiëren",
      what: {
        legend: "Wat verstuur je?",
        identity: {
          title: "Een identiteitscontrole",
          hint: "De persoon bewijst wie hij of zij is, met de stappen van een flow die je kiest.",
        },
        data_access: {
          title: "Mijn gegevens inzien",
          hint: "De persoon vraagt wat je over hem of haar bewaart. Eerst bewijst die wie hij of zij is; de gegevens zijn te zien zodra een beoordelaar het goedkeurt.",
        },
        data_erasure: {
          title: "Mijn gegevens verwijderen",
          hint: "De persoon vraagt je te verwijderen wat je over hem of haar bewaart. Eerst bewijst die wie hij of zij is.",
        },
      },
      channel: "Hoe krijgt de persoon de QR-code?",
      channels: {
        email: {
          title: "Per e-mail versturen",
          hint: "Een mail met de QR-code en een link.",
        },
        onScreen: {
          title: "Op dit scherm tonen",
          hint: "Voor iemand die bij je is.",
        },
        link: {
          title: "Link kopiëren",
          hint: "Je stuurt de link zelf. Hij kan één keer worden gestart, binnen 72 uur.",
        },
      },
      linkReturn: {
        title: "Terugsturen na de controle",
        hint: "Naar {{url}}",
      },
      mailLifetime: "Werkt {{minutes}} minuten na het versturen.",
      submitOnScreen: "Pagina openen",
      submitLink: "Link maken",
      linkTitle: "Link gemaakt",
      linkHint:
        "Stuur deze link naar de persoon, bijvoorbeeld via chat. Hij kan één keer worden gestart, binnen 72 uur; de uitkomst verschijnt op het tabblad Personen.",
      linkOpen: {
        label: "Openen in nieuw tabblad",
        newTab: "(opent een nieuw tabblad)",
      },
      linkDone: "Klaar",
      email: "E-mailadres",
      emailPlaceholder: "naam@example.nl",
      emailRequired: "Vul een geldig e-mailadres in.",
      diplomasOnScreen:
        "Deze flow vraagt om een adres, diploma's of een Verzekeringsbericht, die worden opgegeven op de pagina waar de controle loopt, dus hij loopt op dit scherm of als link.",
      notLinkable:
        "Deze flow wordt niet per e-mail of als link verstuurd, dus de persoon doorloopt hem op dit scherm.",
      addName: {
        title: "Naam van de persoon toevoegen",
        hint: "Staat in je lijst tot de controle klaar is; daarna de naam van hun document.",
        passNote: "Nodig om de naam op hun document te vergelijken.",
      },
      onlyThisPerson: {
        title: "Alleen deze persoon laten slagen",
        hint: "De naam en geboortedatum op hun document moeten kloppen, anders wordt de controle afgewezen.",
      },
      name: "Naam",
      birthDate: "Geboortedatum",
      required: "(verplicht)",
      nameRequired: "Vul de naam van de persoon in.",
      birthDateRequired: "Vul de geboortedatum in.",
      flow: "Flow",
      submit: "Verzoek versturen",
      cancel: "Annuleren",
      noFlowsAdmin: "Maak eerst een flow aan, op de pagina Flows.",
      noFlowsMember:
        "Een beheerder moet eerst een flow beschikbaar maken voor leden voordat je een verzoek kunt versturen.",
      referencePhotoFlows:
        "Flows die het gezicht vergelijken met je eigen foto van de persoon staan hier niet: jouw systeem verstuurt die via de API, met de foto.",
    },
    onScreen: {
      title: "Een persoon verifiëren",
      missingFlow:
        "Deze flow bestaat niet meer of kan hier niet worden verstuurd. Ga terug en kies een andere.",
      identityInReview:
        "Je identiteitscontrole is klaar. Iemand beoordeelt hem nadat je hier klaar bent.",
      steps: {
        overview: "Wat er wordt verzameld",
        document: "Je document fotograferen",
        method: "Kies een app",
        session: "Scan de QR-code",
        address: "Adres",
        documents: "Documenten",
      },
      overview: {
        heading: "{{name}} wil je identiteit verifiëren",
        headingEmbedded: "Bevestig je identiteit",
        headingFollowUp: "Nog één stap",
        introFollowUp: "Nu met {{sources}}. {{name}} ontvangt daarbij:",
        intro: "Je bevestigt je identiteit met {{sources}}. {{name}} ontvangt:",
        noData: "Alleen de uitkomst: of je identiteit is geverifieerd.",
        why: "Waarom:",
        whyButton: "Waarom dit wordt gevraagd: {{item}}",
        moreInfo: "Meer informatie",
        yiviPrivacy: "Privacyverklaring van de Yivi Business Wallet",
        retention_one:
          "Yivi verwijdert deze gegevens uiterlijk {{count}} dag na afloop van de controle. De organisatie die om de controle vraagt, bewaart wat zij nodig heeft.",
        retention_other:
          "Yivi verwijdert deze gegevens uiterlijk {{count}} dagen na afloop van de controle. De organisatie die om de controle vraagt, bewaart wat zij nodig heeft.",
        support: "Vragen? {{contact}}",
        privacy: "Privacyverklaring",
        cancel: "Annuleren",
        continue: "Verder",
      },
      consent: {
        sources: {
          personal_data: "je persoonsgegevens uit de BRP",
          passport: "je paspoort",
          identity_card: "je identiteitskaart",
          residence_permit: "je verblijfsdocument",
          drivers_license: "je rijbewijs",
        },
        documents: {
          passport: "paspoort",
          identity_card: "identiteitskaart",
          residence_permit: "verblijfsdocument",
          drivers_license: "rijbewijs",
        },
        labels: {
          registeredData: "Naam en persoonsgegevens",
          bsn: "Burgerservicenummer (BSN)",
        },
        dg1: {
          registered:
            "Je naam en geboortedatum uit de BRP, en of je de Nederlandse nationaliteit hebt.",
          document:
            "Je naam, geboortedatum en nationaliteit, en het nummer en de vervaldatum van je {{documents}}.",
          licence:
            "Je naam en geboortedatum, en het nummer en de vervaldatum van je rijbewijs.",
          mixed:
            "Je naam, geboortedatum en nationaliteit. Met je {{documents}} ook het nummer en de vervaldatum daarvan.",
        },
        dg1WithoutBirthDate: {
          registered:
            "Je naam uit de BRP, en of je de Nederlandse nationaliteit hebt.",
          document:
            "Je naam en nationaliteit, en het nummer en de vervaldatum van je {{documents}}.",
          licence: "Je naam, en het nummer en de vervaldatum van je rijbewijs.",
          mixed:
            "Je naam en nationaliteit. Met je {{documents}} ook het nummer en de vervaldatum daarvan.",
        },
        dg11: {
          registered: "Je burgerservicenummer (BSN) uit de BRP.",
          document:
            "Je persoonsnummer (BSN), als je {{documents}} dat op de chip heeft staan.",
          mixed:
            "Je BSN uit de BRP. Met je {{documents}} je BSN, als de chip dat heeft staan.",
          mixedBsnOnly: "Je BSN, als je je persoonsgegevens uit de BRP deelt.",
        },
        ageOver: {
          registered:
            "Alleen of je oud genoeg bent, bepaald uit de BRP: niet je geboortedatum.",
          document:
            "Alleen of je oud genoeg bent, bepaald uit je {{documents}}: niet je geboortedatum.",
          mixed:
            "Alleen of je oud genoeg bent, bepaald uit de BRP of je {{documents}}: niet je geboortedatum.",
        },
        photos: {
          sides: "Foto's van de voor- en achterkant van je {{documents}}.",
          sidesWithPassport:
            "Foto's van de voor- en achterkant van je {{documents}}. Bij een paspoort is de achterkant de pagina met je BSN.",
          sidesPassportFront:
            "Foto's van de voor- en achterkant van je {{documents}}. Van een paspoort alleen de voorkant.",
          passportFront: "Een foto van de voorkant van je paspoort.",
        },
      },
      attributeDetails: {
        dg2: "Je pasfoto op de chip van je {{documents}}.",
        chip_checks: "Of de chip echt en onveranderd is.",
        selfie: "Een foto van je gezicht tijdens de controle.",
        biometrics:
          "Hoe goed je gezicht overeenkomt met de foto op je {{documents}}.",
      },
      method: {
        heading: "Hoe wil je je verifiëren?",
        only: "Je hebt hiervoor de {{app}} op je telefoon nodig.",
        yivi: {
          title: "Yivi-app",
          detail:
            "Deel het paspoort, de identiteitskaart of de verblijfsvergunning die al in je Yivi-app staat.",
          detailPersonalData:
            "Deel een document of je persoonsgegevens (geladen met DigiD) die deze controle accepteert, uit je Yivi-app.",
        },
        idem: {
          title: "Idem-app",
          detail:
            "Scan je paspoort of identiteitskaart met de Idem-app en houd het tegen je telefoon om de chip te lezen.",
        },
        back: "Terug",
      },
      documentScan: {
        heading: "Fotografeer je identiteitsbewijs",
        headings: {
          passport: "Fotografeer je paspoort",
          identity_card: "Fotografeer je ID-kaart",
          residence_permit: "Fotografeer je verblijfsdocument",
          drivers_license: "Fotografeer je rijbewijs",
        },
        hint: "Maak hieronder in de beveiligde scan een foto van {{documents}}.",
        sides: {
          passport: "de voor- en achterkant van je paspoort",
          identity_card: "de voor- en achterkant van je ID-kaart",
          residence_permit: "de voor- en achterkant van je verblijfsdocument",
          drivers_license: "de voor- en achterkant van je rijbewijs",
        },
        passportHint: "Bij een paspoort is de achterkant de pagina met je BSN.",
        passportFront: "de voorkant van je paspoort",
        frameTitle: "ID-scan",
        start: "Document fotograferen",
        finishing: "Foto's toevoegen…",
        loading: "De beveiligde scan wordt geladen…",
        cancelled: "De foto's zijn niet gemaakt. Probeer het opnieuw.",
        retry: "Opnieuw proberen",
      },
      scan: {
        yiviHeading: "Scan met de Yivi-app",
        yiviHint:
          "Open de Yivi-app en scan deze code, of tik op de knop als deze pagina op je telefoon staat.",
        openYivi: "Openen in de Yivi-app",
        getYivi: "Nog geen Yivi-app? Download hem via de",
        appStore: "App Store",
        playStore: "Google Play",
        yiviPrivacy: "Yivi's privacyregels",
        yiviPrivacyUrl: "https://www.yivi.app/privacy",
        idemHeading: "Scan met de Idem-app",
        idemHint: "Open de Idem-app en scan deze code vanuit de app.",
        openIdem: "Openen in de Idem-app",
        starting: "De sessie wordt gestart…",
        expiresIn: "Geldig voor {{time}}",
        expired: "Deze code is verlopen.",
        restart: "Opnieuw beginnen",
        startedElsewhere:
          "Deze controle is in een ander venster gestart: ga daar verder in de app.",
        inProgress: "De sessie is geopend op de telefoon.",
        newCode: "Nieuwe code tonen",
        connectedHeading: "Verder in de Idem-app",
        connectedHint:
          "De sessie is geopend op de telefoon. Wordt de app gesloten, dan verschijnt hier een code om verder te gaan.",
        finishedHeading: "De Idem-app is klaar",
        finishedHint:
          "De telefoon heeft zijn deel gedaan. De controle wordt op deze pagina afgerond.",
        awayHeading: "De Idem-app is gesloten",
        awayHint:
          "Scan deze code met de Idem-app om verder te gaan waar de sessie was, op dezelfde of een andere telefoon.",
        newCodeLoading: "Nieuwe code ophalen…",
        newCodeHint:
          "App gesloten of een andere telefoon? Met een nieuwe code ga je verder waar de sessie was.",
      },
      yiviEnded: "De sessie in de Yivi-app is beëindigd: {{reason}}",
      yiviShared: "Gedeeld vanuit de Yivi-app. De verificatie wordt afgerond…",
      yiviCodes: {
        documentNotAccepted: "deze flow accepteert het gedeelde document niet.",
        ageNotDisclosed:
          "het gedeelde document gaf niet aan of je oud genoeg bent.",
        faceNotVerified: "de gezichtscontrole in de ID-scan is niet gelukt.",
      },
      ended: {
        title: "Deze controle is beëindigd",
        message:
          "De controle is niet op tijd afgerond, dus er is niets gedeeld.",
      },
      outcome: {
        steps: {
          kinds: {
            address: "Adres",
            diplomas: "Diploma",
            employment: "Verzekeringsbericht",
          },
          state: {
            received: "Ontvangen",
            checking: "Wordt gecontroleerd",
            rejected: "Niet geaccepteerd",
            missing: "Niet ontvangen",
            open: "Nog te doen",
          },
        },
        approved: {
          title: "Identiteit geverifieerd",
          message: "De controle is afgerond.",
        },
        rejected: {
          title: "Niet geverifieerd",
          message: "De controle is niet gelukt.",
        },
        refused: {
          title: "Verzoek geweigerd",
          message:
            "Je hebt bewezen wie je bent, maar je verzoek is niet ingewilligd.",
        },
        legalRetention: {
          title: "Je gegevens kunnen nog niet verwijderd worden",
          until: "Al je gegevens kunnen vanaf {{date}} verwijderd worden.",
        },
        expired: {
          title: "Sessie beëindigd",
          message: "De controle is niet op tijd afgerond.",
        },
        review: {
          title: "Wacht op beoordeling",
          message:
            "De controle is klaar en wordt handmatig beoordeeld voordat er een besluit is.",
        },
        cancelled: {
          title: "Controle gestopt",
          message:
            "Er is geen identiteitscontrole gedaan en er is niets gedeeld.",
        },
        back: "Terug naar het overzicht",
        again: "Opnieuw verifiëren",
      },
    },
    people: {
      title: "Alle personen",
      subtitle: "Iedereen naar wie je een controle stuurde, op elke flow.",
      allFlows: "Alle flows",
      details: "Details",
    },
    sessions: {
      sealCheckedAgain: "Nadat een beoordelaar het zegel opnieuw controleerde",
      review: {
        reasonRequired: "Geef een reden: die wordt bewaard in het auditlog.",
        reasonTooLong: "Houd de reden op maximaal {{max}} tekens.",
      },
      dataRequest: {
        download: "Gegevens downloaden",
        downloadUntil: "Beschikbaar tot {{date}}",
        downloadClosed: "De download was beschikbaar tot {{date}}.",
      },
      method: "App",
      timeline: "Tijdlijn",
      noEvents: "Nog niets vastgelegd.",
      identity: {
        audited:
          "Het openen van een afgeronde sessie wordt vastgelegd in het auditlog.",
        reveal: "Tonen",
        enlargePhoto: "{{name}} vergroten",
        revealPhoto: "{{name}} tonen",
        conceal: "Verbergen",
        photo: "Documentfoto",
        referencePhoto: "Foto die met het verzoek is meegestuurd",
        noDocument:
          "Geen: het gezicht is vergeleken met de foto die met het verzoek is meegestuurd",
        selfie: "Selfie",
        documentImage: "Voorkant van het document",
        documentImageBack: "Achterkant van het document",
        none: "Geen identiteit: de controle is niet goedgekeurd.",
        name: "Naam",
        birthDate: "Geboortedatum",
        nationality: "Nationaliteit",
        dutch: "Nederlands",
        notDutch: "Niet Nederlands",
        bsn: "BSN",
        ageOver: "{{age}} jaar of ouder",
        ageOverYes: "Ja",
        ageOverNo: "Nee",
        document: "Document",
        expiryDate: "Document geldig tot",
        passiveAuth: "Echtheid chip",
        activeAuth: "Chip is geen kopie",
        personalData: "Persoonsgegevens (BRP)",
        faceMatch: "Gezichtsvergelijking",
        liveness: "Echtheid persoon",
        documentCheck: "Documentcontrole",
        documentVerdicts: {
          authentic: "Echt",
          doubtful: "Twijfelachtig",
          fake: "Niet echt",
        },
        documentFields: "Gedrukte gegevens",
        documentZones: "MRZ gelijk aan gedrukte tekst",
        zonesDiffer: "verschil in: {{fields}}",
        zoneValues: "MRZ: {{mrz}} · gedrukt: {{printed}}",
        zoneFields: {
          surname: "achternaam",
          given_names: "voornamen",
          surname_and_given_names: "achternaam en voornamen",
          document_number: "documentnummer",
          date_of_birth: "geboortedatum",
          date_of_expiry: "vervaldatum",
          sex: "geslacht",
          nationality_code: "nationaliteit",
          issuing_state_code: "land van uitgifte",
          personal_number: "BSN",
        },
        checks: {
          valid: "Geldig",
          invalid: "Ongeldig",
          not_performed: "Niet uitgevoerd",
          passed: "Geslaagd",
          failed: "Mislukt",
        },
      },
      filters: {
        all: "Alle ({{number}})",
        in_progress: "Bezig ({{number}})",
        review: "Te beoordelen ({{number}})",
        verified: "Geverifieerd ({{number}})",
        failed: "Mislukt ({{number}})",
        expired: "Verlopen ({{number}})",
      },
      retention_one:
        "Persoonsgegevens worden {{count}} dag na afloop van een controle gewist. Het resultaat en het auditspoor blijven.",
      retention_other:
        "Persoonsgegevens worden {{count}} dagen na afloop van een controle gewist. Het resultaat en het auditspoor blijven.",
      retentionLegal:
        "Persoonsgegevens van identiteitscontroles worden minstens {{period}} na afloop bewaard, zoals de wet vereist. Het resultaat en het auditspoor blijven.",
      retentionOwnLegal:
        "Je ziet de controles die jij verstuurde. Persoonsgegevens van identiteitscontroles worden minstens {{period}} na afloop bewaard.",
      retentionOwn_one:
        "Je ziet de controles die jij verstuurde. Persoonsgegevens worden {{count}} dag na afloop van een controle gewist.",
      retentionOwn_other:
        "Je ziet de controles die jij verstuurde. Persoonsgegevens worden {{count}} dagen na afloop van een controle gewist.",
      viaApiKey: "API-token · {{name}}",
      result: "Resultaat",
      started: "Gestart",
      duration: "Duur",
      details: "Details van controle {{id}}",
      flowVersion: "Flowversie",
      fullId: "Referentie",
      reason: "Reden",
      completed: "Afgerond",
      purgeAt: "Persoonsgegevens gewist op",
      expectedSubject: "Verwachte persoon",
      expectedSubjectValue:
        "Naam en geboortedatum gecontroleerd tegen het document",
      address: {
        title: "Adres",
        none: "Geen adres ingevuld.",
        declared:
          "Zelf opgegeven: zoals de persoon het invulde, niet gecontroleerd tegen een document.",
        verified:
          "Zelf opgegeven: het adres bestaat in de Nederlandse adresregistratie (BAG), maar is niet bevestigd als woonadres van de persoon.",
        unchecked:
          "Zelf opgegeven: de Nederlandse adresregistratie was niet bereikbaar om het te controleren.",
        unsupported:
          "Zelf opgegeven: alleen Nederlandse adressen worden gecontroleerd in een register.",
        registered:
          "Bevestigd: gelijk aan het woonadres uit de BRP dat de persoon deelde vanuit de Yivi-app.",
        registeredMismatch:
          "Wijkt af van het woonadres uit de BRP dat de persoon deelde vanuit de Yivi-app.",
        registeredTitle: "Woonadres (BRP)",
        review: {
          pending:
            "Wacht op een beoordelaar die het adres bevestigt. De identiteitscontrole verandert niet.",
          confirmed: "Een beoordelaar heeft het adres bevestigd.",
          rejected:
            "Een beoordelaar heeft het adres afgewezen. De identiteitscontrole verandert niet.",
          lapsed:
            "Niemand heeft het adres op tijd beoordeeld. De identiteitscontrole verandert niet.",
        },
        openReview: "Open de beoordeling",
        tag: {
          pending: "Adres in beoordeling",
          confirmed: "Adres bevestigd",
          rejected: "Adres afgewezen",
          lapsed: "Adresbeoordeling verlopen",
        },
        toReview: "Gaat naar een beoordelaar",
      },
      diplomas: {
        title: "Diploma's",
        none: "Geen diploma toegevoegd.",
        number: "DUO-nummer {{number}}",
        review: {
          pending:
            "Wacht op een beoordelaar die over de diploma's beslist. De identiteitscontrole verandert niet.",
          confirmed: "Een beoordelaar heeft de diploma's geaccepteerd.",
          rejected:
            "Een beoordelaar heeft de diploma's afgewezen. De identiteitscontrole verandert niet.",
          lapsed:
            "Niemand heeft de diploma's op tijd beoordeeld. De identiteitscontrole verandert niet.",
        },
      },
      employment: {
        title: "Verzekeringsbericht",
        none: "Geen Verzekeringsbericht geüpload.",
        statementDate: "Verzekeringsbericht van {{date}}",
        noRelations: "Geen huidig dienstverband of uitkering bekend bij UWV",
        employed: "Heeft nu werk: ja",
        notEmployed: "Heeft nu werk: nee",
        benefit: "Uitkering",
        otherIncome: "Ander inkomen",
        payrollTaxNumber: "Loonheffingennummer {{number}}",
        period: "sinds {{from}}, laatst aangegeven {{to}}",
        source:
          "Uit het Verzekeringsbericht van UWV, gecontroleerd op het zegel van UWV en op de geverifieerde naam en geboortedatum. Alleen het dienstverband dat op de datum van het bericht loopt wordt bewaard.",
        review: {
          pending:
            "Wacht op een beoordelaar die over het Verzekeringsbericht beslist. De identiteitscontrole verandert niet.",
          confirmed:
            "Een beoordelaar heeft het Verzekeringsbericht geaccepteerd.",
          rejected:
            "Een beoordelaar heeft het Verzekeringsbericht afgewezen. De identiteitscontrole verandert niet.",
          lapsed:
            "Niemand heeft het Verzekeringsbericht op tijd beoordeeld. De identiteitscontrole verandert niet.",
        },
      },
      parts: {
        identity: "Identiteit",
        kinds: {
          address: "Adres",
          diplomas: "Diploma",
          employment: "Verzekeringsbericht",
        },
        state: {
          not_started: "Niet gestart",
          open: "Wacht op de persoon",
          to_review: "Te beoordelen",
          done: "Klaar",
          accepted: "Geaccepteerd",
          rejected: "Afgewezen",
          lapsed: "Beoordeling verlopen",
          not_provided: "Niet aangeleverd",
        },
        summary: {
          needs_review: "Beoordeling nodig",
          in_progress: "Bezig",
          incomplete: "Onvolledig",
          complete: "Compleet",
        },
      },
      purged: "Persoonsgegevens gewist",
      purgedSubject: "Gewist",
      failedBecause: "{{status}} · {{reason}}",
    },
    settings: {
      days_one: "{{count}} dag",
      days_other: "{{count}} dagen",
    },
    webhookState: {
      delivering: "Levert af",
      deliveringCode: "Levert af · {{code}}",
      failing: "Faalt · {{code}} sinds {{since}}",
      failingNoAnswer: "Faalt · geen antwoord sinds {{since}}",
      notConfigured: "Niet ingesteld",
    },
    secret: {
      copy: "Kopiëren",
      copied: "Gekopieerd",
      done: "Ik heb het bewaard",
    },
    brands: {
      sections: "Huisstijl",
      sectionOrg: "Je organisatie",
      sectionBrands: "Merken voor klanten ({{count}})",
      title: "Merken",
      hint: "Eén merk per klant voor wie je mensen controleert. Een sessie met een merk toont de naam, het logo en de kleuren van dat merk op de gehoste pagina, in de mail en in de Idem-app. Kies een merk als je een sessie verstuurt, of geef het id mee als brandId via de API.",
      add: "Merk toevoegen",
      none: "Nog geen merken.",
      edit: "Bewerken",
      remove: "Verwijderen",
      removeConfirm: {
        title: "{{name}} verwijderen?",
        message: "Sessies met dit merk tonen vanaf dan je eigen huisstijl.",
        confirm: "Merk verwijderen",
      },
      newTitle: "Nieuw merk",
      editTitle: "{{name}} bewerken",
      editHint:
        "Wat iemand ziet in een sessie met dit merk. Een leeg veld gebruikt dat van je organisatie.",
      namePlaceholder: "De naam van de klant",
      nameRequired: "Een merk heeft een naam nodig.",
      look: "Uiterlijk",
      lookHint:
        "Wat de persoon ziet in de mail, op de gehoste pagina en in de Idem-app. Leeg gebruikt het thema van je organisatie.",
      font: "Lettertype",
      orgFont: "Dat van je organisatie",
      colors: {
        primary: "Hoofdkleur",
        header: "Kopkleur",
        headerHint:
          "De bovenkant van de gehoste pagina als link (niet in een iframe) en van de schermen van de Idem-app. Kies een donkere kleur: een lichte negeert de app.",
        text: "Tekst",
        surface: "Achtergrond",
        link: "Links",
      },
      back: "Terug",
      save: "Merk opslaan",
    },
    branding: {
      title: "Jouw huisstijl",
      hint: "Gebruikt in de verificatiemail, op de gehoste pagina en in de Idem-app, voor elke flow. Een flow kan een eigen huisstijl hebben, op het tabblad Huisstijl van die flow.",
      displayName: "Weergavenaam",
      displayNameHint:
        "Ondertekent de mail en het onderwerp. Leeg gebruikt de naam van de organisatie.",
      logo: "Logo",
      logoSet: "Huidig logo",
      noLogo: "Geen logo: de weergavenaam staat er in plaats daarvan",
      logoHint: "PNG, JPEG, GIF of WebP, hooguit 512 KB.",
      upload: "Uploaden",
      replace: "Vervangen",
      removeLogo: "Verwijderen",
      primaryColor: "Primaire kleur",
      hexColor: "Hexkleur",
      orgColor: "Standaard",
      swatches: {
        green: "Groen",
        blue: "Blauw",
        red: "Rood",
        black: "Zwart",
      },
      colorInvalid: "Vul een hexkleur in zoals #1F5B4A.",
      primaryColorHint:
        "Voor knoppen en het merkteken. De tekst erop wordt aangepast voor contrast.",
      secondaryColor: "Secundaire kleur",
      secondaryColorHint:
        "Gebruikt voor staplabels en badges in de Idem-app en op de gehoste pagina.",
      themeTitle: "Huisstijl",
      themeHint:
        "De rest van de uitstraling van de organisatie in de Idem-app en op de gehoste pagina: dezelfde opties als het thema van de organisatie. Leeg houdt het standaardontwerp.",
      supportContact: "Supportcontact",
      supportPlaceholder: "klantenservice@example.nl",
      privacyUrl: "URL van de privacyverklaring",
      privacyPlaceholder: "https://example.nl/privacy",
      hidePoweredBy:
        "Laat de regel “Mogelijk gemaakt door Yivi” weg op de gehoste pagina",
      showTheme: "Toon deze uitstraling in de Idem-app en op de gehoste pagina",
      showThemeHint:
        "Uit: zij houden hun eigen uitstraling. De verificatiemail gebruikt haar altijd.",
      discard: "Verwerpen",
      save: "Huisstijl opslaan",
    },
    legalRetention: {
      title: "Wettelijke bewaartermijn",
      hint_one:
        "Zonder wettelijke termijn worden persoonsgegevens {{count}} dag na afloop van een controle gewist.",
      hint_other:
        "Zonder wettelijke termijn worden persoonsgegevens {{count}} dagen na afloop van een controle gewist.",
      switch:
        "We moeten deze gegevens volgens de wet een bepaalde tijd bewaren",
      switchHint:
        "Bijvoorbeeld wanneer een sectorwet je verplicht een identiteitsbewijs te bewaren.",
      keepFor: "Bewaren gedurende",
      unit: "Eenheid",
      units: {
        years: "jaar",
        months: "maanden",
      },
      period: {
        years_one: "{{count}} jaar",
        years_other: "{{count}} jaar",
        months_one: "{{count}} maand",
        months_other: "{{count}} maanden",
      },
      countedFrom: "Geteld vanaf het einde van elke controle.",
      amountInvalid:
        "Vul een geheel getal in van minstens 1, en hooguit 50 jaar.",
      reason: "Reden, getoond aan de persoon",
      reasonEn: "English",
      reasonNl: "Nederlands",
      reasonRequired:
        "Geef de reden in beide talen, elk hooguit {{max}} tekens.",
      changes: {
        title: "Wat dit verandert",
        keep: "Elke flow bewaart persoonsgegevens minstens {{period}}. Een flow mag ze langer bewaren, niet korter.",
        erase:
          "Mijn gegevens verwijderen wordt geweigerd gedurende de {{period}} na afloop van een controle. De persoon ziet de reden en de datum waarop de gegevens verwijderd kunnen worden.",
        access: "Mijn gegevens inzien blijft werken.",
      },
      removeConfirm: {
        title: "Wettelijke bewaartermijn verwijderen?",
        message_one:
          "Identiteitscontroles worden dan alleen nog bewaard zo lang hun flow zegt, of {{count}} dag na afloop voor een flow zonder eigen bewaartermijn. Elke controle die langer geleden is afgelopen, verliest binnen het uur haar persoonsgegevens, in de wallet en in de verificatiedienst, en Mijn gegevens verwijderen wordt niet meer geweigerd. Dit kan niet ongedaan worden gemaakt.",
        message_other:
          "Identiteitscontroles worden dan alleen nog bewaard zo lang hun flow zegt, of {{count}} dagen na afloop voor een flow zonder eigen bewaartermijn. Elke controle die langer geleden is afgelopen, verliest binnen het uur haar persoonsgegevens, in de wallet en in de verificatiedienst, en Mijn gegevens verwijderen wordt niet meer geweigerd. Dit kan niet ongedaan worden gemaakt.",
        confirm: "Bewaartermijn verwijderen",
      },
      shortenConfirm: {
        title: "Wettelijke bewaartermijn verkorten tot {{period}}?",
        message:
          "Elke identiteitscontrole die meer dan {{period}} geleden is afgelopen en voorbij de eigen bewaartermijn van haar flow is, verliest binnen het uur haar persoonsgegevens, in de wallet en in de verificatiedienst. Dit kan niet ongedaan worden gemaakt.",
        confirm: "Bewaartermijn verkorten",
      },
      discard: "Verwerpen",
      save: "Opslaan",
    },
    dataRequests: {
      title: "Gegevensverzoeken van personen",
      intro:
        "Elke organisatie biedt deze twee aan, zoals de AVG vereist. De persoon bewijst eerst wie hij of zij is: Document scannen, Chip van het document lezen, Gezichtscontrole (eIDAS Substantieel).",
      access: {
        title: "Mijn gegevens inzien",
        hint: "De persoon ziet wat je van hem of haar bewaart, zodra een beoordelaar het goedkeurt.",
        state: "Altijd aan",
      },
      erasure: {
        title: "Mijn gegevens verwijderen",
        hint: "Beschikbaar zodra de wettelijke termijn hieronder voor de gegevens van die persoon voorbij is.",
        after: "Na {{period}}",
        anyTime: "Meteen",
      },
      whoDecides: {
        legend: "Wie beslist",
        review: {
          label: "Een beoordelaar beslist over elk verzoek",
          hint: "Er wordt niets verwijderd totdat iemand het in Beoordelingen goedkeurt.",
        },
        automatic: {
          label: "Automatisch verwijderen als het zeker is",
          hint: "Controles die met hetzelfde document zijn bewezen, worden meteen verwijderd. Een beoordelaar beslist over controles die alleen op naam of e-mailadres overeenkomen.",
        },
      },
    },
    redirectOrigins: {
      title: "Terugstuur-origins",
      hint: "Eén per regel, zoals https://portal.example.com, of https://*.example.com voor elk subdomein. Een gehoste pagina mag de persoon naar deze origins terugsturen en daarop worden ingesloten.",
      save: "Opslaan",
    },
    reviews: {
      title: "Beoordelingen",
      subtitle:
        "Controles en gegevensverzoeken die op het besluit van een persoon wachten. Oudste eerst.",
      notAllowed:
        "Alleen beheerders en leden met het recht om te beoordelen kunnen beoordelen.",
      tabsLabel: "Toon",
      alsoDecided: "Al beoordeeld in deze sessie",
      decidedAutomatically:
        "Automatisch beslist door de controle, zonder beoordelaar.",
      nextPart: "Volgende: {{part}}",
      tabs: {
        all: "Alles",
        checks: "Identiteitscontroles",
        steps: "Extra stappen",
        data: "Gegevensverzoeken",
        closed: "Afgehandeld",
      },
      columns: {
        person: "Persoon",
        what: "Wat",
        why: "Waarom het wacht",
        since: "Wacht sinds",
        outcome: "Uitkomst",
        closed: "Afgehandeld",
        action: "Actie",
      },
      review: "Beoordeel",
      view: "Bekijk",
      reviewOf: "Beoordeel {{name}}",
      viewOf: "Bekijk {{name}}",
      empty: "Er wacht niets op een besluit.",
      emptyClosed: "Er is nog niets afgehandeld.",
      identityCheck: "Identiteitscontrole",
      addressCheck: "Adres",
      employmentCheck: "Verzekeringsbericht",
      diplomasCheck: "Diploma's",
      seal: {
        why: "Het zegel kon bij het uploaden niet worden gecontroleerd, omdat de EU-vertrouwenslijsten of de intrekkingsserver van de uitgever niet bereikbaar waren. Controleer het opnieuw voordat je beslist.",
        unchecked_one:
          "{{count}} bestand heeft nog een ongecontroleerd zegel. Je kunt deze stap pas accepteren als het zegel is gecontroleerd.",
        unchecked_other:
          "{{count}} bestanden hebben nog een ongecontroleerd zegel. Je kunt deze stap pas accepteren als elk zegel is gecontroleerd.",
        checkAgain: "Zegel opnieuw controleren",
        checked:
          "De zegels zijn gecontroleerd. Het resultaat staat per bestand.",
        files_one:
          "{{count}} bestand ging naar beoordeling omdat het zegel bij het uploaden niet gecontroleerd kon worden",
        files_other:
          "{{count}} bestanden gingen naar beoordeling omdat het zegel bij het uploaden niet gecontroleerd kon worden",
        states: {
          waiting: "Zegel nog niet gecontroleerd",
          kept: "Zegel gecontroleerd, bewaard",
          refused: "Geweigerd",
          notChecked: "Nooit gecontroleerd",
        },
        reasons: {
          signatureInvalid:
            "Het zegel klopt niet. Het bestand is na het verzegelen gewijzigd, of het komt niet van de uitgever.",
          holderMismatch: "Het document staat op naam van een ander.",
          notADocument: "Dit is geen leesbaar document van de uitgever.",
          stale: "Het Verzekeringsbericht is ouder dan 30 dagen.",
          duplicate:
            "Hetzelfde document was al toegevoegd, dus deze kopie is niet bewaard.",
        },
      },
      diplomas: {
        title: "Diploma's beoordelen",
        whyTitle: "Waarom dit op jou wacht",
        whyAlways:
          "Deze flow laat de diploma's door een beoordelaar goedkeuren. Het zegel van DUO op elk uittreksel klopt, en elk uittreksel staat op naam van de persoon.",
        decisionTitle: "Besluit",
        confirm: "Diploma's accepteren",
        reject: "Diploma's afwijzen",
        confirmed: "De diploma's zijn geaccepteerd.",
        rejected: "De diploma's zijn afgewezen.",
        lapsed: "Niemand heeft de diploma's op tijd beoordeeld.",
      },
      employment: {
        title: "Verzekeringsbericht beoordelen",
        whyTitle: "Waarom dit op jou wacht",
        whyAlways:
          "Deze flow laat elk Verzekeringsbericht door een beoordelaar goedkeuren. In dit bericht staat een huidige baan en geen uitkering of ander inkomen.",
        decisionTitle: "Besluit",
        confirm: "Verzekeringsbericht accepteren",
        reject: "Verzekeringsbericht afwijzen",
        confirmed: "Het Verzekeringsbericht is geaccepteerd.",
        rejected: "Het Verzekeringsbericht is afgewezen.",
        lapsed: "Niemand heeft het Verzekeringsbericht op tijd beoordeeld.",
      },
      address: {
        title: "Adres beoordelen",
        whyTitle: "Waarom dit op jou wacht",
        why: "De persoon heeft dit adres zelf ingevuld. Geen register bevestigt dat diegene daar woont, dus een beoordelaar beslist.",
        whyMismatch:
          "Dit adres wijkt af van het woonadres uit de BRP dat de persoon deelde vanuit de Yivi-app. Misschien is diegene net verhuisd, dus een beoordelaar beslist.",
        whyAlways:
          "Deze flow laat elk adres door een beoordelaar goedkeuren. Het woonadres uit de BRP dat de persoon deelde, bevestigt dit adres.",
        method: "Gecontroleerd met",
        level: "Betrouwbaarheidsniveau",
        decisionTitle: "Besluit",
        confirm: "Adres bevestigen",
        reject: "Adres afwijzen",
        confirmed: "Het adres is bevestigd.",
        rejected: "Het adres is afgewezen.",
        lapsed: "Niemand heeft het adres op tijd beoordeeld.",
      },
      requestedBy: "Aangevraagd door {{name}}",
      provenWith: {
        idem_app: "Bewezen met de Idem-app",
        yivi_app: "Bewezen met de Yivi-app",
        browser: "Bewezen in de browser",
        unknown: "Bewezen",
      },
      why: {
        identity: "De automatische controles konden het niet goedkeuren",
        document_doubtful:
          "De documentscan is {{score}} zeker dat het document echt is; voor goedkeuring is {{needed}} nodig",
        document_unchecked:
          "De documentscan kon niet bepalen of het document echt is",
        document_fields_invalid:
          "De documentscan vond een ongeldige waarde: {{fields}}",
        document_zones_mismatch:
          "De MRZ en de gedrukte tekst op het document verschillen: {{fields}}",
        zonesDiffer: "De MRZ en de gedrukte tekst op het document verschillen",
        unreadRegistered:
          "Kon niet worden vergeleken met de geregistreerde gegevens (BRP): {{fields}}",
        unreadShared:
          "Kon niet worden vergeleken met het document uit de Yivi-app: {{fields}}",
        personal_data_mismatch:
          "De achternaam op het document wijkt af van de BRP",
        address: "Zelf opgegeven adres, geen register bevestigt het",
        addressMismatch: "Wijkt af van het woonadres (BRP)",
        data_access:
          "Een beoordelaar keurt elk verzoek om gegevens in te zien goed",
        data_erasure:
          "Een beoordelaar keurt elk verzoek om gegevens te verwijderen goed",
        no_current_employment:
          "In het Verzekeringsbericht staat geen huidige baan",
        current_benefit:
          "In het Verzekeringsbericht staat een lopende uitkering van UWV",
        alwaysReview: "De flow laat elk identiteitsbewijs beoordelen",
        addressAlways: "De flow laat elk adres beoordelen",
        employmentAlways: "De flow laat elk Verzekeringsbericht beoordelen",
        diplomasAlways: "De flow laat de diploma's beoordelen",
        sealUnchecked:
          "Het digitale zegel kon bij het uploaden niet worden gecontroleerd",
        current_other_income:
          "In het Verzekeringsbericht staat ander lopend inkomen zonder gewerkte uren",
      },
      answerBy: "Antwoord voor {{date}}",
      outcome: {
        approved: "Goedgekeurd",
        rejected: "Afgewezen",
        confirmed: "Adres bevestigd",
        addressRejected: "Adres afgewezen",
        addressLapsed: "Adresbeoordeling verlopen",
        employmentConfirmed: "Verzekeringsbericht geaccepteerd",
        employmentRejected: "Verzekeringsbericht afgewezen",
        employmentLapsed: "Beoordeling Verzekeringsbericht verlopen",
        diplomasConfirmed: "Diploma's geaccepteerd",
        diplomasRejected: "Diploma's afgewezen",
        diplomasLapsed: "Beoordeling diploma's verlopen",
      },
      footer:
        "Beheerders en leden met het recht om te beoordelen zien deze pagina.",
      footerWho: "Wie dat heeft: <members>Leden</members>.",
      back: "Terug naar beoordelingen",
      decided: {
        by: "Besloten door {{name}} · {{when}}",
        at: "Besloten · {{when}}",
        reason: "Reden: {{reason}}",
      },
      notWaiting: {
        approved:
          "Dit verzoek wacht niet meer op een besluit. Het is goedgekeurd.",
        rejected:
          "Dit verzoek wacht niet meer op een besluit. Het is afgewezen.",
        other: "Dit verzoek wacht niet meer op een besluit.",
      },
      check: {
        findings: {
          title: "Wat je moet controleren",
          hint: "Vergelijk dit met de foto's hieronder.",
          printed: "Gedrukt op het document",
          mrz: "In de MRZ (de codestrook)",
          document: "Op het document",
          personal_data: "Geregistreerd (BRP)",
          shared: "Gedeeld vanuit de Yivi-app",
          nothingRead: "Niets gelezen",
          nothingShared: "Niet beschikbaar",
          notShown: "De waarden worden hier niet getoond.",
          authenticity: "Is het document echt?",
          uncheckedNote:
            "De scan gaf geen score en geen reden. Beoordeel op de foto of het document echt lijkt.",
          onceApproved:
            "Als je goedkeurt, wordt dit gebruikt: {{value}}. Wijs de controle af als dat niet is wat er op het document staat.",
          expectedSubject:
            "Deze controle is voor één bepaalde persoon. Als de gebruikte naam of geboortedatum niet van die persoon is, wordt de controle na je goedkeuring alsnog afgewezen.",
          unnamed: "Gegevens op het document",
          unnamedNote: "De scan gaf niet aan bij welk veld.",
          invalid: "De scan vindt deze waarde ongeldig.",
          mismatch: "De gedrukte tekst en de MRZ zijn niet gelijk.",
          otherThanRegistered:
            "Op het document staat iets anders dan in de geregistreerde gegevens (BRP).",
          doubted: {
            personal_data:
              "Dit wijkt af van de geregistreerde gegevens (BRP), maar de scan heeft het misschien verkeerd gelezen.",
            shared:
              "Dit wijkt af van het document uit de Yivi-app, maar de scan heeft het misschien verkeerd gelezen.",
          },
          notCompared: {
            personal_data:
              "Dit kon niet worden vergeleken met de geregistreerde gegevens (BRP).",
            shared:
              "Dit kon niet worden vergeleken met het document uit de Yivi-app.",
          },
          same: "Alleen de schrijfwijze verschilt: hoofdletters, accenten, spaties of leestekens.",
          mrzShorter: "Ontbreekt of is afgekapt in de MRZ: {{missing}}.",
          printedShorter:
            "Ontbreekt of is afgekapt in de gedrukte tekst: {{missing}}.",
          longName:
            "Dat kan bij een lange naam, omdat de MRZ weinig ruimte heeft.",
        },
        photosTitle: "Foto's",
        title: "Een identiteitscontrole beoordelen",
        why: {
          title: "Waarom dit op jou wacht",
          alwaysReview:
            "Deze flow laat elk identiteitsbewijs door een beoordelaar goedkeuren. Bekijk de automatische controles hieronder voordat je beslist.",
          body: "De automatische controles konden deze identiteitscontrole niet zelf goedkeuren. Bekijk de uitkomsten hieronder voordat je beslist.",
          no_current_employment:
            "De identiteit is geverifieerd, maar in het Verzekeringsbericht staat geen huidige baan. Bekijk het dienstverband hieronder.",
          current_benefit:
            "De identiteit is geverifieerd, maar in het Verzekeringsbericht staat een lopende uitkering van UWV. Bekijk het dienstverband hieronder.",
          current_other_income:
            "De identiteit is geverifieerd, maar in het Verzekeringsbericht staat ander lopend inkomen zonder gewerkte uren: een pensioen, AOW, bijstand of een laatste betaling. Bekijk het dienstverband hieronder.",
        },
        auto: {
          title: "Automatisch gecontroleerd",
          none: "Er is geen automatische controle gemeld.",
          documentGenuine: "Het document is echt",
          documentFields: "De gedrukte gegevens zijn geldig",
          documentZones: "De MRZ is gelijk aan de gedrukte tekst",
          doubtful: "Twijfelachtig",
          chipGenuine: "De gegevens op de chip zijn echt en ongewijzigd",
          chipNotCopy: "De chip is geen kopie",
          livePerson: "Een echte persoon, geen foto of video",
          faceMatch: "Het gezicht komt overeen met de documentfoto",
          passed: "Geslaagd",
          failed: "Mislukt",
          notPerformed: "Niet uitgevoerd",
        },
        data: {
          title: "Gegevens van de chip",
          expires: "Verloopt",
          level: "Bereikt niveau",
          levelOnceApproved: "{{level}}, na goedkeuring",
        },
        decision: {
          title: "Jouw besluit",
          question:
            "Is wat {{name}} heeft gestuurd echt, en is het van die persoon?",
          approve: "Ja, keur de controle goed",
          reject: "Nee, wijs de controle af",
          wrong: "Wat klopt er niet",
          wrongOptions: {
            someoneElse: "Het is van iemand anders",
            altered: "Het lijkt aangepast",
            notAsked: "Het is niet wat gevraagd was",
            other: "Iets anders",
          },
          reason: "Reden",
          reasonHint:
            "Verplicht. Wordt met jouw naam in het auditlogboek bewaard; de persoon ziet het niet.",
          choiceRequired: "Kies of je de controle goedkeurt of afwijst.",
          submit: "Beslis",
          approveSubmit: "Controle goedkeuren",
          rejectSubmit: "Controle afwijzen",
          approved: "De controle is goedgekeurd.",
          rejected: "De controle is afgewezen.",
        },
        own: {
          sent: "Je hebt deze controle zelf verstuurd, dus een andere beoordelaar beslist erover.",
          subject:
            "Deze controle gaat over jou, dus een andere beoordelaar beslist erover.",
        },
      },
      dataRequest: {
        asked: "Gevraagd door {{name}} op {{date}}.",
        askedPurged: "Gevraagd op {{date}}.",
        answerBy: "Antwoord voor {{date}} (de AVG geeft één maand).",
        who: {
          title: "Wie vraagt het",
          provenWith: "Bewezen met",
          chip: "chip",
          faceMatch: "live gezichtsvergelijking",
          level: "Bereikt niveau",
        },
        found: {
          title: "Gevonden gegevens van deze persoon",
          data_access:
            "Vink aan wat je deelt. Controles die met hetzelfde document zijn bewezen staan aangevinkt; de andere zijn mogelijk van iemand anders.",
          data_erasure:
            "Vink aan wat je verwijdert. Controles waarvan naam en geboortedatum van een geverifieerde chip zijn gelezen staan aangevinkt, met hetzelfde document of een ander: ze zijn van deze persoon. Haal het vinkje weg bij wat bewaard moet blijven.",
          closed: "Wat er per controle is besloten.",
          none: "Er is in je organisatie geen andere controle van deze persoon gevonden.",
          unfinished:
            "Een controle die nooit is afgerond heeft geen bewezen identiteit om mee te vergelijken: alleen het e-mailadres of de ingetypte naam komt overeen. Vink hem alleen aan als hij van deze persoon is.",
          unfinishedErasure:
            "Een controle die nooit is afgerond heeft geen bewezen identiteit om mee te vergelijken: alleen het e-mailadres of de ingetypte naam komt overeen. Vink hem aan als hij van deze persoon is om hem ook te verwijderen; de rest wordt verwijderd als de bewaartermijn van je organisatie afloopt.",
          heldUntil: "Wettelijk bewaard tot {{date}}",
          held: "Een controle die je wettelijk moet bewaren kan nog niet worden verwijderd, dus je kunt hem niet aanvinken. Het verzoek om hem te verwijderen wordt afgewezen tot de getoonde datum.",
          levels: {
            strong: "Hetzelfde document",
            probable: "Dezelfde naam en geboortedatum",
            email: "Hetzelfde e-mailadres",
            name: "Dezelfde naam",
          },
          erased: "Verwijderd",
          approved: "Goedgekeurd",
          kept: "Bewaard",
        },
        decision: {
          title: "Jouw besluit",
          data_erasure_one: "Verwijder {{count}} controle.",
          data_erasure_other: "Verwijder {{count}} controles.",
          data_access_one:
            "Open de gegevens van {{count}} controle om te downloaden.",
          data_access_other:
            "Open de gegevens van {{count}} controles om te downloaden.",
          kept_one: "De andere {{count}} blijft.",
          kept_other: "De andere {{count}} blijven.",
          erasedAlready_one:
            "{{count}} controle is al automatisch verwijderd. Wijs je af, dan blijft de rest bewaard.",
          erasedAlready_other:
            "{{count}} controles zijn al automatisch verwijderd. Wijs je af, dan blijft de rest bewaard.",
          reason: "Reden",
          reasonHint:
            "Verplicht. Wordt met jouw naam in het auditlogboek bewaard.",
          approve_data_erasure_one: "Verwijder {{count}} controle",
          approve_data_erasure_other: "Verwijder {{count}} controles",
          approve_data_access_one: "Open {{count}} controle",
          approve_data_access_other: "Open {{count}} controles",
          refuse: "Wijs het verzoek af",
          confirmTitle_one: "{{count}} controle verwijderen?",
          confirmTitle_other: "{{count}} controles verwijderen?",
          confirmMessage:
            "De persoonsgegevens in de controles die je hebt aangevinkt, en in dit verzoek, worden direct verwijderd en kunnen niet worden hersteld. De controles blijven als vastlegging zonder die gegevens.",
          approved: "Het verzoek is goedgekeurd.",
          rejected: "Het verzoek is afgewezen.",
          restKept: "De rest blijft bewaard.",
        },
      },
    },
    developers: {
      title: "Ontwikkelaars",
      subtitle:
        "Alles in de Business Wallet werkt zonder installatie. Kom hier alleen om hetzelfde vanuit je eigen software te doen: maak een token om de API aan te roepen en voeg een endpoint toe dat de resultaten ontvangt.",
      adminOnly: "Alleen een beheerder kan deze pagina zien.",
      signingApi: {
        title: "Onderteken-API",
        note: "Dezelfde API-tokens openen ook de onderteken-API op {{path}}: maak een ondertekenverzoek met een pdf en de ondertekenaars, haal de ondertekenlink van elke ondertekenaar op, lees de status en download de ondertekende pdf.",
      },
    },
    apiKeys: {
      title: "API-tokens",
      nameRequired: "Vul een naam in.",
      intro:
        "Met een token start je software controles op elke flow en leest ze de resultaten. Je kunt het hier altijd opnieuw tonen.",
      create: "Token aanmaken",
      name: "Naam",
      nameHint:
        "Zodat je je tokens uit elkaar kunt houden, bijvoorbeeld het systeem dat het gebruikt.",
      created: "Aangemaakt",
      lastUsed: "Laatst gebruikt",
      neverUsed: "Nooit",
      empty: "Nog geen tokens.",
      actions: "Acties",
      revoke: "Intrekken",
      revokeNamed: "{{name}} intrekken",
      show: "Tonen",
      showNamed: "{{name}} tonen",
      shownTitle: "Token “{{name}}”",
      shownHint:
        "Bewaar het veilig, bijvoorbeeld in de geheimenopslag van je backend. Het tonen van een token komt in het auditlog.",
      notRevealable: "Kan niet getoond worden",
      notRevealableHint:
        "Dit token is gemaakt voordat tokens opnieuw getoond konden worden. Maak een nieuw token aan en trek dit in om het te vervangen.",
      revokeConfirm: {
        title: "{{name}} intrekken?",
        message:
          "Alles wat dit token gebruikt, werkt meteen niet meer. Dit kan niet ongedaan worden gemaakt.",
      },
      createdTitle: "Kopieer je token nu",
      createdHint:
        "Bewaar het token “{{name}}” veilig, bijvoorbeeld in de geheimenopslag van je backend.",
      createdNote:
        "Je kunt het later opnieuw tonen met Tonen, naast het token.",
    },
    webhooks: {
      endpoint: "Webhook-endpoint",
      formHint:
        "De wallet stuurt een ondertekend bericht naar deze URL als een sessie geverifieerd is, mislukt, verloopt of als de persoonsgegevens gewist zijn.",
      url: "URL",
      urlPlaceholder: "https://api.example.nl/hooks/yivi-proofing",
      events: "Gebeurtenissen",
      save: "Endpoint opslaan",
      delivering: "Levert af",
      failing: "Faalt",
      secret: "Ondertekeningsgeheim",
      retries: "Herhalingen",
      retriesValue_one:
        "Exponentieel uitstel, tot {{count}} poging binnen 24 uur",
      retriesValue_other:
        "Exponentieel uitstel, tot {{count}} pogingen binnen 24 uur",
      queued_one: "{{count}} resultaat wacht op een nieuwe poging",
      queued_other: "{{count}} resultaten wachten op een nieuwe poging",
      test: "Testbericht sturen",
      rotate: "Geheim vernieuwen",
      edit: "Bewerken",
      remove: "Verwijderen",
      rotateConfirm: {
        title: "Ondertekeningsgeheim vernieuwen?",
        message:
          "Berichten worden vanaf nu met het nieuwe geheim ondertekend, ook de berichten die op een nieuwe poging wachten. Nog 24 uur dragen ze ook een handtekening met het oude geheim, zodat je ontvanger blijft werken terwijl je hem op het nieuwe geheim instelt.",
      },
      removeConfirm: {
        title: "Webhook-endpoint verwijderen?",
        message:
          "Er worden geen berichten meer naartoe gestuurd, en de berichten die op een nieuwe poging wachten vervallen.",
      },
      secretTitle: "Je ondertekeningsgeheim",
      secretHint:
        "Kopieer het nu en bewaar het bij je ontvanger: het wordt niet opnieuw getoond. Controleer er de Yivi-Signature-header mee.",
      recent: "Recente afleveringen",
      columns: {
        event: "Gebeurtenis",
        session: "Sessie",
        response: "Antwoord",
        sent: "Verstuurd",
      },
      defaultBody:
        "Er worden geen berichten verstuurd. Resultaten staan op het tabblad Personen van elke flow, zijn op te vragen via de API en staan in de auditlog.",
      defaultHint:
        "Host je een eigen ontvanger? Voeg de URL toe en elk ondertekend bericht wordt daarheen gepost, voor alle flows.",
      useOwn: "Endpoint toevoegen",
      noDeliveries: "Nog geen berichten verstuurd.",
      queuedTag: "In de wachtrij",
      noAnswer: "Geen antwoord",
      retrying_one: "poging {{count}} mislukt, opnieuw",
      retrying_other: "{{count}} pogingen mislukt, opnieuw",
      gaveUp: "opgegeven",
    },
  },
  identityProofingFlows: {
    title: "Flows",
    subtitle:
      "Een flow bepaalt welke gegevens worden gevraagd en het minimale betrouwbaarheidsniveau. Open een flow om te zien welke personen hij heeft geïdentificeerd.",
    adminOnly:
      "Alleen een beheerder van deze organisatie kan verificatieflows beheren.",
    notCompletable: "Kan niet vanuit de wallet verstuurd worden",
    referencePhoto: "Eigen foto, via API",
    versionShort: "v{{version}}",
    versionLong: "Versie {{version}}",
    edit: "Flow bewerken",
    columns: {
      flow: "Flow",
      assurance: "Betrouwbaarheid",
      people: "Personen, 30 dagen",
      preselected: "Voorgeselecteerd",
      members: "Leden mogen gebruiken",
      open: "Openen",
    },
    open: "{{name}} openen",
    selection: {
      empty: "Nog geen flows. Maak er een aan met Nieuwe flow.",
      default: "Standaard",
      members: "Leden",
      save: "Beschikbare flows opslaan",
    },
    page: {
      notFound: "Deze flow bestaat niet.",
      backToFlows: "Terug naar de flows",
      defaultFlow: "Standaardflow",
      tabsLabel: "Flow",
      people: "Personen",
    },
    editTabs: {
      check: "Controle",
      branding: "Huisstijl",
      hosted: "Gehoste pagina",
    },
    brand: {
      title: "Merk voor deze flow",
      hint: "Sessies op deze flow tonen dit merk in de mail, op de gehoste pagina en in de Idem-app. Een sessie die je met een ander merk verstuurt, toont dat merk.",
      label: "Merk",
      org: "Zelfde als de organisatie",
      none: "Je hebt nog geen merken.",
      override:
        "Bij het versturen van een sessie kun je nog een ander merk kiezen.",
      manage: "Merken beheren onder Instellingen › Huisstijl",
    },
    branding: {
      title: "Huisstijl voor deze flow",
      hint: "Gebruikt in de verificatiemail, op de gehoste pagina en in de Idem-app van deze flow, voor iemand buiten de organisatie.",
      which: "Welke huisstijl",
      same: {
        title: "Zelfde als de organisatie",
        noLogo: "geen logo",
        change: "Wijzigen onder Instellingen › Huisstijl",
      },
      custom: {
        title: "Eigen huisstijl voor deze flow",
        hint: "Voor een product met een eigen naam of uiterlijk. Velden die je leeg laat gebruiken die van de organisatie.",
      },
      orgEmpty: "Organisatie: leeg",
      logoInherited: "Het logo van de organisatie",
      preview: {
        wallet: "Business wallet",
        caption: "Voorbeeld",
        mail: "Verificatiemail",
        app: "Idem-app",
        hosted: "Gehoste pagina",
        appNote:
          "Het eerste scherm van de Idem-app als de persoon het verzoek opent.",
        idem: {
          title: "Verzoek",
          heading: "{{party}} wil je identiteit verifiëren",
          requestedBy: "Aangevraagd door {{org}}",
          expiresIn_one: "Dit verzoek verloopt over {{count}} minuut.",
          expiresIn_other: "Dit verzoek verloopt over {{count}} minuten.",
          theyWillReceive: "Zij ontvangen",
          stepByStep:
            "Je gegevens gaan stap voor stap naar de verificatiedienst, zodat je op een ander apparaat verder kunt. {{party}} ontvangt ze pas als je afrondt. Stop je, dan worden ze verwijderd zodra dit verzoek verloopt.",
          continue: "Doorgaan",
          decline: "Weigeren",
          items: {
            documentIdentity:
              "Documentidentiteit (naam, geboortedatum, documentnummer, vervaldatum)",
            additionalDetails: "Aanvullende persoonsgegevens (persoonsnummer)",
            facePhoto: "Je pasfoto uit de chip van het document",
            chipChecks: "Controles op de echtheid van het document",
            biometrics: "Resultaat van de gezichtsverificatie",
            ageOver: "Of je {{age}} jaar of ouder bent",
            ageCheck: "Of je oud genoeg bent",
            everything: "Alles wat de app uit je document leest",
          },
        },
      },
      dropConfirm: {
        title: "De huisstijl van de organisatie gebruiken?",
        message:
          "De eigen weergavenaam, het logo, de kleur, het supportcontact en de URL van de privacyverklaring van deze flow worden verwijderd. De mail, de gehoste pagina en de Idem-app tonen daarna de huisstijl van de organisatie.",
        confirm: "Die van de organisatie gebruiken",
      },
    },
    hosted: {
      title: "Gehoste pagina",
      hint: "De pagina die iemand opent via een link of e-mail voor deze flow.",
      enabled: "Toestaan dat deze flow als link wordt verstuurd",
      enabledHint:
        "Leden kunnen dan “Link kopiëren” of e-mail kiezen als ze iemand verifiëren.",
      followUp: "Volgt op een andere flow",
      followUpHint:
        "Voor een tweede flow voor dezelfde persoon, direct na een eerste. Het toestemmingsscherm heet dan “Nog één stap”, slaat de introductie en het contact over, en toont alleen wat deze flow verzamelt.",
      locales: "Talen",
      localesHint:
        "De pagina opent in de taal van het verzoek, anders in de browsertaal van de persoon.",
      localesRequired: "Houd minstens één taal aan.",
      reasonsMissing:
        "Vul eerst op het tabblad Controle de redenen in voor {{languages}}: elk onderdeel dat de flow verzamelt heeft er een nodig in elke taal die de pagina aanbiedt.",
      openCheck: "Naar het tabblad Controle",
      completion: "Als de controle klaar is",
      returnUrl: {
        label: "Terugkeerpagina",
        hint: "Optioneel. Links voor deze flow sturen de persoon hierheen, tenzij het verzoek een eigen pagina noemt. Hij moet op een van de terugstuur-origins staan onder Instellingen › Gegevens en privacy.",
        placeholder: "https://portal.example.com/geverifieerd",
      },
      completions: {
        redirect: {
          title: "Terug naar je website",
          hint: "Naar het adres dat bij het verzoek hoort, anders naar de terugkeerpagina hieronder. Zonder een van beide een bedankpagina.",
        },
        done: {
          title: "Altijd een bedankpagina tonen",
          hint: "Verzoeken kunnen geen terugkeeradres meegeven.",
        },
      },
      save: "Opslaan",
      preview: "Voorbeeld · eerste stap",
      previewNote: "Gebruikt de huisstijl van deze flow.",
    },
    versions: {
      title: "Versies",
      hint: "Verzoeken die al verstuurd zijn houden de versie waarmee ze begonnen. Activeer een eerdere versie om terug te gaan.",
      active: "Actief",
      activate: "Activeren",
    },
    steps: {
      document_capture: "Document scannen",
      nfc_read: "Chip van het document lezen",
      document_photo: "Document fotograferen",
      face_verification: "Gezichtscontrole",
      address: "Adres invullen",
      documents: "Documenten uploaden ({{documents}})",
    },
    documents: {
      diploma: "DUO-diploma",
      employment: "UWV-Verzekeringsbericht",
    },
    bsnPolicies: {
      retrieve: "Het volledige BSN bewaren",
      mask: "De laatste 3 cijfers bewaren",
      omit: "Weglaten",
    },
    assuranceLevels: {
      low: "Laag",
      substantial: "Substantieel",
    },
    checks: {
      passiveAuth: "De gegevens op de chip zijn echt en ongewijzigd",
      chipAuth: "De chip is geen kopie",
      faceMatch: "Het gezicht komt overeen met de documentfoto",
      liveness: "Een levend persoon, geen foto of video",
    },
    attributes: {
      dg1: "Naam en documentgegevens",
      age_over: "Leeftijdscontrole",
      dg11: "Persoonsnummer (BSN)",
      dg2: "Pasfoto van de chip",
      chip_checks: "Uitkomst chipcontroles",
      document_image: "Foto's van het document",
      selfie: "Selfie",
      biometrics: "Scores gezichtscontrole",
    },
    attributeHints: {
      dg1: "Naam, geboortedatum, nationaliteit, en het type, nummer en de vervaldatum van het document.",
      age_over:
        "Alleen of de persoon de minimumleeftijd of ouder is, bepaald uit de geboortedatum op de chip of de documentfoto. Nooit de datum zelf: aangevinkt met Naam en documentgegevens komen die zonder geboortedatum.",
      dg11: "Alleen als de chip het bevat; veel chips niet.",
      dg2: "De pasfoto van de houder op de chip, getoond naast de selfie.",
      chip_checks: "Of de chip echt bleek en geen kopie.",
      document_image:
        "De voor- en achterkant van een ID-kaart of rijbewijs, en van een paspoort de voorkant, plus de pagina met het BSN als de flow het BSN bewaart.",
      selfie:
        "De foto van het gezicht die tijdens de gezichtscontrole is gemaakt.",
      biometrics:
        "Hoe goed het gezicht overeenkwam met de documentfoto, en of het een levend persoon was.",
    },
    kinds: {
      identity: { title: "Identiteitscontrole" },
      data_access: { title: "Mijn gegevens inzien" },
      data_erasure: { title: "Mijn gegevens verwijderen" },
    },
    dataRequests: {
      title:
        "Mijn gegevens inzien en Mijn gegevens verwijderen zijn altijd beschikbaar",
      hint: "Elke organisatie biedt deze twee AVG-verzoeken. Het zijn geen flows die je bewerkt.",
      link: "Instellingen › Gegevens en privacy",
    },
    new: {
      title: "Nieuwe flow",
    },
    wizard: {
      unsaved:
        "Je keuzes in deze flow zijn nog niet opgeslagen. Als je weggaat, ben je ze kwijt.",
      title: {
        new: "Nieuwe flow",
        edit: "Flow bewerken",
      },
      editing: {
        title: "Je bewerkt de flow “{{name}}”, versie {{version}}",
        hint: "Opslaan maakt versie {{next}}, die elk nieuw verzoek gebruikt. Verzoeken die al verstuurd zijn houden versie {{version}}.",
      },
      stepsLabel: "Stappen",
      stepOf: "Stap {{n}} van {{total}}: {{name}}",
      stepNames: {
        start: "Start en sterkte",
        needs: "Wat je nodig hebt",
        how: "Hoe de persoon het doet",
        explain: "Uitleg en privacy",
        create: "Controleren en aanmaken",
        save: "Controleren en opslaan",
      },
      continue: "Verder",
      back: "Terug",
      create: "Flow aanmaken",
      save: "Opslaan als versie {{version}}",
      name: "Naam van de flow",
      nameHint:
        "De naam van deze flow, zodat jij en je collega's hem terugvinden. Het voorbeeld stelt er een voor. De persoon ziet hem nooit.",
      info: "Meer over {{item}}",
      start: {
        title: "Waarvoor is deze flow?",
        hint: "Kies het voorbeeld dat het meest lijkt op wat je klant vroeg. Het vult alleen de volgende stappen in: daar kun je elke keuze nog aanpassen.",
        replace: {
          title: "Ander voorbeeld kiezen?",
          message:
            "Dit vervangt je keuzes bij Sterkte, Wat je nodig hebt en Hoe de persoon het doet. De naam, je redenen en Privacy en versturen blijven.",
          confirm: "Vervangen",
        },
        templates: {
          age: {
            title: "Leeftijdscheck",
            hint: "Tickets, alcohol, kansspelen. Je leert alleen dat de persoon oud genoeg is. Zonder selfie kan iemand het document van een ander gebruiken.",
            name: "Leeftijdscheck 18+",
            tag: "Idem- of Yivi-app",
          },
          kyc: {
            title: "Ken je klant",
            hint: "Een rekening of contract openen. Naam, documentgegevens en een controle dat de persoon de houder is.",
            name: "Klant aanmelden",
            tag: "Idem- of Yivi-app",
          },
          employee: {
            title: "Nieuwe medewerker",
            hint: "Identiteit plus een diploma en een werkgeversverklaring, elk gecontroleerd bij de uitgever.",
            name: "Medewerker aanmelden",
            tag: "Idem- of Yivi-app · browser",
          },
          address: {
            title: "Identiteit en adres",
            hint: "Naam en een adres, een Nederlands adres gecontroleerd in de BAG. Het document wordt als echt gecontroleerd.",
            name: "Lid worden",
            tag: "Idem- of Yivi-app · browser",
          },
          browser: {
            title: "Geen app nodig",
            hint: "Foto van het document en selfie in de browser. Geen eis aan de sterkte.",
            name: "Snelle identiteitscheck",
            tag: "Browser",
          },
          empty: {
            title: "Vanaf nul beginnen",
            hint: "Alleen de uitkomst. Voeg toe wat je nodig hebt.",
            name: "Nieuwe flow",
            tag: "",
          },
        },
      },
      notices: {
        ageYivi:
          "De Yivi-app staat uit: die beantwoordt alleen 12, 16, 18, 21 en 65.",
        ageYiviAction: "Gebruik 18",
        ageNoSelfie:
          "Iedereen met een echt document van iemand die oud genoeg is komt erdoor, ook met dat van een ander.",
        ageNoSelfieAction: "Gezichtscontrole toevoegen",
        noMailPhoto:
          "Deze flow kan niet per e-mail: de foto van het document gebeurt op de pagina die de persoon opent.",
        noMailStep:
          "Deze flow kan niet per e-mail: de adres- of uploadstap gebeurt op de pagina die de persoon opent.",
      },
      needs: {
        title: "Wat moet je weten over de persoon?",
        hint: "Vink alleen aan wat je nodig hebt. Verderop leg je elk onderdeel uit aan de persoon.",
        outcome: {
          title: "De uitkomst",
          hint: "Geslaagd of niet, en welke controles slaagden. Altijd inbegrepen.",
        },
        groups: {
          person: "Over de persoon",
          records: "Bewijs voor je administratie",
        },
        tags: {
          browser: "Browser · geen e-mail",
          chip: "Vraagt de chip",
          selfie: "Voegt een selfie toe",
        },
        items: {
          age: {
            title: "Dat ze oud genoeg zijn",
            hint: "Alleen ja of nee, berekend uit de geboortedatum. Nooit de datum zelf.",
            example: "Om te controleren dat je 18 of ouder bent.",
          },
          details: {
            title: "Hun naam en documentgegevens",
            hint: "Naam, geboortedatum, nationaliteit, en het soort document, het nummer en de vervaldatum.",
            example: "Om je naam op het contract te zetten.",
          },
          holder: {
            title: "Dat ze de houder van het document zijn",
            hint: "Een selfie, gecontroleerd op een levend persoon en vergeleken met de foto in het document. Je krijgt de uitkomst, niet de selfie.",
            example: "",
          },
          bsn: {
            title: "BSN",
            hint: "Alleen als het document het bevat, en veel doen dat niet. Standaard bewaar je alleen de laatste 3 cijfers.",
            example: "Om je aan te melden bij de Belastingdienst.",
          },
          address: {
            title: "Hun adres",
            hint: "Ingevuld door de persoon na de identiteitscontrole. Een Nederlands adres wordt gecontroleerd in de BAG.",
            example: "Om je bestelling naar het juiste adres te sturen.",
          },
          diploma: {
            title: "Hun diploma",
            hint: "Na de identiteitscontrole geüpload als pdf, gecontroleerd op het zegel en op de naam en geboortedatum van de persoon.",
            example: "Om het diploma te controleren dat de functie vraagt.",
          },
          employment: {
            title: "Een werkgeversverklaring",
            hint: "Na de identiteitscontrole geüpload als pdf, gecontroleerd op het zegel en op de naam en geboortedatum van de persoon.",
            example: "Om je inkomen voor het contract te controleren.",
          },
          chipChecks: {
            title: "Uitkomsten van de chipcontrole",
            hint: "Of de chip echt bleek en niet gekopieerd.",
            example: "Om te laten zien dat het document is gecontroleerd.",
          },
          faceScores: {
            title: "Scores van de gezichtscontrole",
            hint: "Hoe goed het gezicht overeenkwam, en of het een levend persoon was. Je krijgt de scores, niet de selfie.",
            example: "Om te laten zien dat jij het echt was.",
          },
          chipPhoto: {
            title: "Pasfoto uit de chip",
            hint: "De foto die in de chip staat.",
            example: "Om je aan de balie te herkennen.",
          },
          selfie: {
            title: "De selfie",
            hint: "De foto die tijdens de gezichtscontrole is gemaakt. Alleen deze optie bewaart de selfie. Zonder wordt de selfie na de gezichtsvergelijking verwijderd.",
            example: "Om hem aan de balie te vergelijken.",
          },
          docImages: {
            title: "Foto's van het document",
            hint: "Voor- en achterkant, zoals gefotografeerd. Het gezicht, het BSN en de handtekening zijn vervaagd, tenzij je dat uitzet onder Privacy en versturen.",
            example: "Om een kopie te bewaren voor de wet.",
          },
        },
        notes: {
          detailsAdded:
            "Voor je toegevoegd: een diploma of verklaring wordt vergeleken met de naam en geboortedatum.",
          ageOff:
            "Uit: een leeftijdscheck houdt de geboortedatum achter waarmee een diploma of verklaring wordt vergeleken.",
          holderSubstantial: "Nodig voor de sterkte die je koos.",
          ageWithDetails:
            "Met beide aangevinkt komen de naam en documentgegevens zonder geboortedatum.",
          browserStep:
            "Gebeurt in de browser na de identiteitscontrole: de flow kan op het scherm of als link, niet per e-mail.",
        },
        levelSettles: {
          some: "Je sterkte regelt al: {{list}}. Hieronder kies je wat je daarbovenop wilt.",
          none: "Geen eIDAS-niveau: niets staat vast. Wat je aanvinkt bepaalt de stappen.",
          items: {
            passiveAuth: "dat de chipgegevens echt zijn",
            chipAuth: "dat de chip geen kopie is",
            faceMatch: "dat het gezicht past bij de documentfoto",
            liveness: "dat het een levend persoon is",
          },
        },
        changeStrength: "Sterkte wijzigen",
        records: {
          title: "Bewaar ook bewijs voor je administratie",
          hint: "Uit tenzij je het nodig hebt.",
        },
        decides: {
          legend: "Wie beslist of de controle slaagt?",
          auto: {
            title: "De controles beslissen",
            hint: "Een geslaagde controle telt meteen. Een mislukte controle wordt afgewezen.",
          },
          colleague: {
            title: "Een collega keurt elke identiteitscontrole goed",
            hint: "Ook een geslaagde controle wacht in Beoordelingen tot een collega hem goedkeurt. De persoon wacht ook. Een mislukte controle wordt nog steeds afgewezen.",
          },
          alsoApprove: "Keur ook elk van deze met de hand goed",
        },
        age: "Minstens",
        ageOption: "{{age}} jaar",
        ageKept:
          "Een leeftijd die deze flow al had. Een nieuwe leeftijd kan alleen 12, 16, 18, 21 of 65 zijn, en de Yivi-app beantwoordt alleen die.",
        bsn: "Hoeveel van het BSN je bewaart",
      },
      level: {
        title: "Sterkte: hoe zeker moet je zijn dat het echt deze persoon is?",
        hint: "Elke optie is een eIDAS-niveau. Klik op ⓘ voor wat eIDAS vraagt en wat wij controleren.",
        hintExample:
          "Elke optie is een eIDAS-niveau. Je voorbeeld koos al het gebruikelijke. Klik op ⓘ voor wat eIDAS vraagt en wat wij controleren.",
        brings: "Dit komt mee met deze sterkte",
        bringsNothing:
          "Niets staat vast. Een eIDAS-niveau gaat alleen over de identiteit. Leeftijd, adres, diploma's en bewijs kies je zelf bij Wat je nodig hebt.",
        asks: "eIDAS vraagt:",
        does: "Wij controleren:",
        whyNot: "Waarom nog niet:",
        notYet: "Nog niet beschikbaar",
        recommended: "Aanbevolen voor {{example}}",
        items: {
          none: {
            title: "Geen eis",
            ref: "Geen eIDAS-niveau",
            plain:
              "Alleen de stappen die je kiest lopen. Over het document wordt niets bewezen.",
            apps: "Elke app, of de browser",
            yivi: "",
            asks: "",
            does: "alleen de stappen die je koos.",
          },
          low: {
            title: "Het document is echt",
            ref: "eIDAS Laag",
            plain:
              "Het document is echt en ongewijzigd. Het bewijst niet dat wie het vasthoudt de eigenaar is.",
            apps: "Idem-app of Yivi-app",
            yivi: "",
            asks: "een echt document.",
            does: "chip gelezen, handtekening van de uitgever gecontroleerd.",
          },
          substantial: {
            title: "Het document is echt, en de persoon is de houder",
            ref: "eIDAS Substantieel",
            plain:
              "Het document is echt, en een gezichtscontrole bewijst dat de persoon de eigenaar is.",
            apps: "Idem-app of Yivi-app",
            yivi: "Yivi-app: alleen met een document dat sinds 24 augustus 2026 aan de app is toegevoegd, of BRP-gegevens opgehaald met DigiD Substantieel of Hoog.",
            asks: "Laag, plus bewijs dat de persoon het document in handen heeft, en maatregelen tegen iemand die een document gebruikt dat niet van hem is.",
            does: "chip gelezen, kopiecontrole, live selfie vergeleken met de chipfoto ({{min}} of hoger), verlopen documenten geweigerd.",
          },
          high: {
            title: "De uitgever bevestigt dat het document nog geldig is",
            ref: "eIDAS Hoog",
            plain:
              "De uitgever bevestigt ook dat het document nog geldig is. Nog niet beschikbaar.",
            apps: "",
            yivi: "",
            asks: "Substantieel, plus het document als geldig bevestigd door het register van de uitgever, en het gezicht vergeleken met een officiële bron.",
            does: "het gezicht wordt al vergeleken met de chipfoto die de uitgever ondertekende, maar controleren dat het document nog geldig is vraagt het register van de uitgever, waar we geen toegang toe hebben.",
          },
        },
        names: {
          none: "Geen eIDAS-niveau",
          low: "eIDAS Laag · Het document is echt",
          substantial:
            "eIDAS Substantieel · Het document is echt, en de persoon is de houder",
        },
      },
      explain: {
        title: "Uitleg aan de persoon",
        hint: "Voordat ze beginnen ziet de persoon elk onderdeel dat je vraagt en waarom. Schrijf het voor hen, in elke taal die je pagina aanbiedt.",
        preview: "Voorbeeld",
        reads: "Wat de persoon ziet voordat die begint",
        mockTitle: "{{org}} wil controleren wie je bent",
        mockHint: "Je deelt de onderdelen hieronder. Bij elk staat waarom.",
        noReason: "Nog geen reden",
        nothing:
          "Je ontvangt alleen de uitkomst, dus er valt niets uit te leggen.",
        reason: "Waarom je het nodig hebt · {{language}}",
        reasonOptional: "Waarom je het nodig hebt · {{language}} (optioneel)",
        reasonMissing: "Vul de reden ook in voor {{language}}.",
      },
      edit: {
        overview: "Overzicht",
        changing: "Je wijzigt:",
        done: "Klaar",
        changes: {
          title: "Wat er verandert in versie {{version}}",
          none: "Nog geen wijzigingen",
          noneHint:
            "Nog niets gewijzigd. Klik op Wijzigen bij een onderdeel om alleen dat onderdeel te bewerken.",
          keep: "Verzoeken die al verstuurd zijn houden versie {{version}}.",
          other: "Andere instellingen gewijzigd.",
          name: "Naam: {{from}} → {{to}}",
          receiveAdded: "Je ontvangt ook: {{item}}",
          receiveRemoved: "Je ontvangt niet meer: {{item}}",
          level: "Sterkte: {{from}} → {{to}}",
          stepAdded: "De persoon doet ook: {{step}}",
          stepRemoved: "De persoon doet niet meer: {{step}}",
          apps: "Mensen gebruiken: {{from}} → {{to}}",
          addonOn: "Aangezet: {{addon}}",
          addonOff: "Uitgezet: {{addon}}",
          docAdded: "Ook geaccepteerd: {{document}}",
          docRemoved: "Niet meer geaccepteerd: {{document}}",
          countries: "Uitgegeven door: {{from}} → {{to}}",
          reasons: "De redenen die je geeft zijn gewijzigd.",
          now: "Nu: {{text}}",
        },
      },
      how: {
        title: "Hoe de persoon het doet",
        hint: "Elke keuze hier bepaalt welke app de persoon nodig heeft. Onderaan staat wat het wordt.",
        documents: "Welke documenten accepteer je?",
        docFork: {
          open: "Nog niet gekozen.",
          legend: "Hoe laat de persoon zijn document zien?",
          chip: {
            title: "De chip lezen met de telefoon",
            app: "Vraagt een app",
            hint: "Scan het document en houd het tegen de telefoon. Het sterkste bewijs. Het vraagt een app.",
          },
          photo: {
            title: "Fotograferen in de browser",
            app: "Geen app nodig",
            hint: "Voor- en achterkant, geen app nodig. Ook voor documenten zonder chip.",
          },
          both: {
            title: "Allebei",
            app: "Vraagt een app",
            hint: "Chip lezen in de app, plus foto's van het document in de browser.",
          },
          none: {
            title: "Niet: een selfie vergelijken met een foto die jij stuurt",
            app: "Alleen Idem-app",
            hint: "Voor mensen van wie je al een foto hebt. Je stuurt hem mee met elk verzoek via de API. Alleen de Idem-app. Geen documentgegevens.",
          },
          notPossible: "Hier niet mogelijk: {{reason}}",
          reasons: {
            level: "Nodig voor de sterkte die je koos.",
            items: "Nodig voor wat je uit de chip aanvinkte.",
            chosen: "Je koos ervoor de chip te lezen.",
            example: "Zo ingesteld door het voorbeeld.",
            photos: "Je vroeg om foto's van het document.",
            data: "Je vroeg om gegevens uit het document.",
          },
        },
        documentProvider: {
          legend: "Welke dienst maakt de foto’s?",
          idscan: {
            title: "CM.com ID Scan",
            hint: "De scanpagina van CM.com. Kan in dezelfde scan ook de selfie maken.",
          },
          regula: {
            title: "Regula DocReader",
            hint: "Een Regula Document Reader die deze server zelf host, op de eigen scanpagina van de business wallet. Leest alleen het document.",
          },
          notPossible: "Hier niet mogelijk: {{reason}}",
          reasons: {
            selfie:
              "De selfie wordt in de scan gemaakt, en dat doet alleen CM.com ID Scan.",
            notSetUp: "Niet ingesteld op deze server.",
          },
        },
        faceFork: {
          legend: "Waar wordt de selfie gemaakt?",
          app: {
            title: "In de app",
            hint: "Vergeleken met de foto in de chip.",
          },
          browser: {
            title: "In de browser",
            hint: "Vergeleken met het gefotografeerde document.",
          },
          appReference: {
            title: "In de Idem-app, met een foto die jij stuurt",
            hint: "Vergeleken met de foto die je bij elk verzoek via de API meestuurt, niet met het gefotografeerde document.",
          },
        },
        apps: {
          legend: "Welke apps mag de persoon gebruiken?",
          yivi: {
            title: "Yivi-app",
            hint: "De persoon deelt zijn gegevens vanuit de Yivi-app.",
          },
          idem: {
            title: "Idem-app",
            hint: "De persoon scant zijn document met de Idem-app.",
          },
          both: "Beide aangevinkt: de persoon kiest. Er blijft er minstens één aangevinkt.",
          notPossible: "Hier niet mogelijk: {{reason}}",
          yiviBlocks: {
            reference:
              "Kan een selfie niet vergelijken met een foto die jij stuurt.",
            age: "Beantwoordt alleen de leeftijden 12, 16, 18, 21 en 65.",
          },
          idemBlocks: {
            noStep:
              "Doet geen stap van deze flow: daarvoor is het lezen van de chip of een selfie in de app nodig.",
            personalData:
              "Kan geen BRP-gegevens delen, het enige wat je accepteert.",
          },
        },
        worksIn: {
          appsOpen: "Beide apps kunnen deze flow doen. Kies er minstens één.",
          both: "Mensen kiezen de Yivi-app of de Idem-app.",
          methodOpen:
            "Hangt af van hoe de persoon het document laat zien. Kies dat eerst.",
          faceWhereOpen:
            "Hangt af van waar de selfie wordt gemaakt. Kies dat eerst.",
          browser: "In de browser. Geen app nodig.",
          idemReference:
            "Mensen hebben de Idem-app nodig: alleen die vergelijkt een selfie met jouw foto.",
          idemAge:
            "Mensen hebben de Idem-app nodig. Kies 12, 16, 18, 21 of 65 als leeftijd om de Yivi-app ook toe te staan.",
          idemOff: "Mensen hebben de Idem-app nodig. Je liet de Yivi-app uit.",
          idemOffExample:
            "Mensen hebben de Idem-app nodig. Het voorbeeld zette de Yivi-app uit.",
          yiviOff: "Mensen hebben de Yivi-app nodig. Je liet de Idem-app uit.",
          yiviOffExample:
            "Mensen hebben de Yivi-app nodig. Het voorbeeld zette de Idem-app uit.",
          yiviOnly:
            "Mensen hebben de Yivi-app nodig: geen stap van deze flow gebruikt de Idem-app.",
          yiviPersonalData:
            "Mensen hebben de Yivi-app nodig: deze flow accepteert alleen BRP-gegevens, en die staan in de Yivi-app.",
        },
        addons: {
          costLabel: "Dan:",
          photoToo: {
            title: "Het document ook fotograferen",
          },
          chipAuth: {
            title: "Controleren dat de chip geen kopie is",
            hint: "Active Authentication: weigert een gekopieerde chip. Optioneel in de chipstandaard, dus niet elk document heeft het.",
            cost: "een chip zonder deze functie slaagt nog steeds. De controle wordt alleen overgeslagen.",
          },
          review: {
            title: "Een collega keurt elke identiteitscontrole goed",
            hint: "Ook een controle die slaagt wacht in Beoordelingen. Een mislukte controle wordt nog steeds afgewezen.",
            cost: "de persoon wacht op een collega voordat de controle telt.",
          },
          reviewAddress: {
            title: "Een collega keurt elk adres goed",
            hint: "Ook als de BAG het bevestigt.",
          },
          reviewDiploma: {
            title: "Een collega keurt elk diploma goed",
            hint: "Ook als het zegel en de naam kloppen.",
          },
          reviewEmployment: {
            title: "Een collega keurt elke werkgeversverklaring goed",
            hint: "Ook als het zegel en de naam kloppen.",
          },
        },
        retention: "Hoe lang bewaar je deze gegevens?",
        retentionHint: "Daarna wist de business wallet ze.",
        photos: "Op de foto's van het document",
        blur: "Het BSN en de handtekening vervagen",
        blurHint: "Vervaagt ook de MRZ, omdat daar soms het BSN in staat.",
        blurPortrait: "Het gezicht vervagen",
        blurPortraitHint: "De gedrukte pasfoto en de kleinere kopie ervan.",
        retentionDefault: "Standaard van de organisatie ({{days}} dagen)",
        lifetime: "Hoe lang de QR-code en link geldig blijven",
        lifetimeHint: "Daarna verloopt het verzoek en stuur je een nieuw.",
        lifetimeDefault: "Standaard van de organisatie ({{minutes}} minuten)",
      },
      photoShows: {
        nothing:
          "Op de foto's van het document zijn het gezicht, het BSN en de handtekening vervaagd.",
        face: "Op de foto's van het document is het gezicht zichtbaar. Het BSN en de handtekening zijn vervaagd.",
        bsn: "Op de foto's van het document zijn het BSN en de handtekening zichtbaar. Het gezicht is vervaagd.",
        both: "Op de foto's van het document zijn het gezicht, het BSN en de handtekening zichtbaar.",
      },
      privacy: {
        title: "Privacy en versturen",
        hint: "Ingevuld met de standaardwaarden. Controleer ze voordat je verdergaat.",
      },
      documents: {
        noCountry: "nog geen land gekozen",
        hints: {
          passport: "Elk land.",
          identity_card: "Elk land.",
          residence_permit: "Met een chip.",
          drivers_license: "Heeft een chip, maar geen nationaliteit.",
        },
        personalData: "Persoonsgegevens uit de BRP, met DigiD",
        personalDataInfo:
          "BRP: de Basisregistratie Personen. DigiD: de inlog van de Nederlandse overheid.",
        personalDataHint:
          "Voor mensen zonder een van de documenten hierboven. Alleen gedeeld door de Yivi-app.",
        personalDataBlocked:
          "Niet mogelijk: deze flow loopt niet in de Yivi-app. De Yivi-app {{reason}}",
        personalDataWithDocuments:
          "In de Yivi-app mag de persoon dit in plaats daarvan gebruiken. In de Idem-app gebruiken ze een van de documenten hierboven.",
        personalDataAlone:
          "Met alleen BRP-gegevens staat de Idem-app uit voor deze flow.",
        issuedBy: "Uitgegeven door",
        addPlaceholder: "Een land toevoegen…",
        addHint:
          "Het land dat het document uitgaf. Namen in de taal van de lezer.",
      },
      journey: {
        hint: "Elke kolom is één stap, van boven naar beneden: wat de persoon doet, welke externe dienst het ziet, en wat de business wallet bewaart.",
        rows: {
          person: "De persoon",
          service: "Externe dienst",
          server: "Business wallet",
        },
        gets: "Krijgt:",
        returns: "Geeft terug:",
        keeps: "Bewaart:",
        noService: "Geen: direct naar de business wallet",
        serverName: "Yivi business wallet",
        you: "Jij",
        youNote:
          "Alleen wat je onder Wat je nodig hebt aanvinkte komt bij jou. De business wallet wist alles na {{keep}}.",
        outputs: {
          reviews: {
            title: "Beoordelingen",
            text: "In de wallet: de uitkomst en wat je vroeg.",
            textReview:
              "In de wallet: de uitkomst en wat je vroeg. Elke controle wacht op een collega.",
          },
          api: {
            title: "API",
            text: "De uitkomst en wat je vroeg, op te halen wanneer je wilt.",
          },
          webhook: {
            title: "Webhook",
            info: "Een bericht aan je eigen systeem.",
            text: "Elke statuswijziging. Bij goedkeuring ook de uitkomst.",
          },
        },
        actors: {
          idemOrYivi: "Telefoon: Idem- of Yivi-app",
          idem: "Telefoon: Idem-app",
          yivi: "Telefoon: Yivi-app",
          browser: "Browser",
        },
        sealed: "Versleuteld bewaard voor {{keep}}, daarna gewist.",
        onlyYivi: "Alleen Yivi-app",
        onlyIdem: "Alleen Idem-app",
        document: {
          readOrShare:
            "De Idem-app leest de chip, of de Yivi-app deelt de documentgegevens",
          readOrShareBrp:
            "De Idem-app leest de chip, of de Yivi-app deelt de documentgegevens, of BRP-gegevens geladen met DigiD",
          read: "Scant het document en leest de chip",
          share: "Deelt de documentgegevens vanuit de Yivi-app",
          shareBrp:
            "Deelt de documentgegevens, of BRP-gegevens geladen met DigiD, vanuit de Yivi-app",
          shortRead: "Chip lezen",
          shortShare: "Delen vanuit de Yivi-app",
          yiviInstead:
            "De Yivi-app neemt de plaats in van het lezen van de chip.",
          service: "Yivi-verifier",
          serviceInfo: "Controleert wat de Yivi-app deelt.",
          gets: "Alleen de gegevens die deze flow vraagt, vanuit de Yivi-app.",
          returns: "De gedeelde gegevens, ondertekend door de uitgever.",
          yiviChecks: "Weigert verlopen documenten.",
          yiviChecksSubstantial:
            "Weigert verlopen documenten, en documenten die zonder chip- en gezichtscontrole van de uitgever zijn toegevoegd.",
          yiviChecksBrp:
            "BRP-gegevens tellen alleen als ze met DigiD Substantieel of Hoog zijn opgehaald.",
          checksChip: "Controleert de handtekening van de chip.",
          checksChipCopy:
            "Controleert de handtekening van de chip en dat die geen kopie is.",
          dropsBirthDate:
            "Berekent de leeftijd en laat de geboortedatum daarna weg.",
        },
        photo: {
          action: "Fotografeert de voor- en achterkant van het document",
          short: "Document fotograferen",
          chosen: "Je koos ervoor het document te fotograferen.",
          asked: "Je vroeg om foto's van het document.",
          services: {
            idscan: "CM.com ID Scan",
            regula: "Regula DocReader",
          },
          serviceInfo:
            "Controleert foto's van een document op tekenen van vervalsing.",
          gets: "De foto's van het document.",
          returns: "De gelezen velden en een score voor echtheid.",
          checks: "Controleert de uitkomst.",
          keepsPhotos: "Bewaart de foto's voor jou.",
        },
        face: {
          action: "Maakt een live selfie",
          short: "Selfie maken",
          skippedInYivi:
            "In de Yivi-app is het gezicht al vergeleken toen het document werd toegevoegd.",
          reasons: {
            level: "Nodig om te laten zien dat de persoon de houder is.",
            reference: "Je koos ervoor te vergelijken met je eigen foto.",
            holder: "Je wilt weten dat ze de houder zijn.",
            results: "Je vroeg om uitkomsten van de gezichtscontrole.",
          },
          serviceApp: "Externe gezichtscontrole",
          serviceAppInfo:
            "Een externe partij controleert of de persoon live is en vergelijkt de selfie met de chipfoto.",
          serviceBrowser: "CM.com ID Scan",
          serviceBrowserInfo:
            "Controleert foto's van een document, en vergelijkt de selfie ermee.",
          getsChip: "De selfie, en van de business wallet de chipfoto.",
          getsReference:
            "De selfie, en van de business wallet de foto die jij stuurde.",
          getsBrowser: "De selfie, in dezelfde scan als het document.",
          returns: "Een score voor de overeenkomst, en of de persoon leeft.",
          keepsApp: "Verwijderd 15 minuten nadat de controle eindigt.",
          keepsScores: "Bewaart de scores.",
          keepsPhotos: "Bewaart de gezichtsfoto's, zoals je koos.",
          dropsPhotos:
            "Verwijdert de gezichtsfoto's zodra de vergelijking klaar is.",
        },
        address: {
          action: "Vult zijn adres in",
          short: "Adres invullen",
          actionBoth:
            "Vult zijn adres in, of deelt het geregistreerde adres uit de Yivi-app",
          shortBoth: "Adres invullen of delen",
          actionYivi: "Deelt zijn geregistreerde adres",
          shortYivi: "Adres delen",
          why: "Je vroeg om hun adres.",
          service: "BAG",
          serviceInfo: "Het Nederlandse adressenregister.",
          gets: "Postcode en huisnummer, alleen Nederlandse adressen.",
          returns: "De adressen op dat nummer.",
          server: "Bewaart het adres voor {{keep}}, wist het daarna.",
        },
        upload: {
          diploma: {
            action: "Uploadt zijn diploma als pdf",
            short: "Diploma uploaden",
            why: "Je vroeg om hun diploma.",
          },
          employment: {
            action: "Uploadt zijn werkgeversverklaring als pdf",
            short: "Verklaring uploaden",
            why: "Je vroeg om een werkgeversverklaring.",
          },
          service: "Certificaatdienst van de uitgever",
          gets: "Alleen het serienummer van het ondertekeningscertificaat.",
          returns: "Of het certificaat nog geldig is.",
          server:
            "Controleert het zegel en de naam. Bewaart het voor {{keep}}, wist het daarna.",
        },
      },
      review: {
        headingNew: "Je maakt een flow die {{checks}} controleert",
        headingEdit: "Je bewerkt een flow die {{checks}} controleert",
        checks: {
          identity: "de identiteit",
          age: "de leeftijd",
          selfie: "een live selfie",
          address: "het adres",
          diploma: "het diploma",
          employment: "het dienstverband",
          nothing: "nog niets",
        },
        story: {
          label: "Wat deze flow doet",
          person: "De persoon {{steps}}.",
          nothing: "De persoon doet niets.",
          stepJoin: ", daarna ",
          and: " en ",
          apps: {
            both: "Ze gebruiken de Yivi-app of de Idem-app.",
            browser: "Geen app nodig.",
            idem: "Ze hebben de Idem-app nodig.",
            yivi: "Ze hebben de Yivi-app nodig.",
          },
          receive: "Je ontvangt de uitkomst, {{items}}.",
          receiveOnly: "Je ontvangt alleen de uitkomst.",
          decidesAuto: "De controles beslissen.",
          decidesColleague: "Een collega keurt elke controle goed.",
          erased: "Alles wordt gewist na {{keep}}.",
        },
        problems: "Los dit eerst op",
        problemReason: "Geef de persoon een reden voor: {{item}}.",
        change: "Wijzigen",
        done: "Klaar",
        changeLabel: "{{part}} wijzigen",
        receive: {
          title: "Wat je ontvangt",
          hint: "De uitkomst van elke controle, in Beoordelingen en via de API.",
          outcome: "De uitkomst",
          outcomeDetail:
            "Goedgekeurd, afgewezen met de reden, of wachtend op een collega. Met elke controle en of die slaagde.",
          outcomeReview:
            "Goedgekeurd, afgewezen met de reden, of wachtend op een collega (je vroeg elke controle goed te keuren). Met elke controle en of die slaagde.",
          levelMust:
            "Elke controle voor “{{level}}” moet slagen, anders wordt de controle afgewezen.",
          details: {
            age: "Ja of nee: of de persoon minstens de leeftijd is die je koos.",
            details:
              "Naam, geboortedatum, nationaliteit, en het soort document, het land van afgifte en de vervaldatum.",
            detailsNoBirthDate:
              "Naam, nationaliteit, en het soort document, het land van afgifte en de vervaldatum. Zonder geboortedatum, omdat je ook de leeftijdscheck vraagt.",
            holder:
              "Of de selfie overeenkwam met het document en een levend persoon was: geslaagd of niet.",
            bsn: "Het BSN, als de chip het heeft, zoals je BSN-instelling toestaat.",
            address:
              "Het adres dat de persoon invulde, en of de BAG het bevestigde (Nederlandse adressen).",
            diploma:
              "Het diploma, en of het zegel en de naam en geboortedatum kloppen.",
            employment:
              "De werkgeversverklaring, en of het zegel en de naam en geboortedatum kloppen.",
            chipChecks: "Elke chipcontrole en de uitkomst: echte gegevens.",
            chipChecksCopy:
              "Elke chipcontrole en de uitkomst: echte gegevens, geen kopie.",
            faceScores:
              "De score van de gezichtsvergelijking en de uitkomst van de levendheidscontrole.",
            chipPhoto: "De foto uit de chip.",
            selfie: "De selfie die tijdens de gezichtscontrole is gemaakt.",
            docImages: "Voor- en achterkant van het document.",
          },
          apps: { idem: "Idem-app:", yivi: "Yivi-app:" },
          idem: {
            checks: "De app doet deze controles tijdens de sessie.",
          },
          yivi: {
            personalData:
              "Met BRP-gegevens: de naam, de geboortedatum en of de persoon Nederlander is. Geen document.",
            holder:
              "Geen gezichtscontrole tijdens de sessie: het gezicht of de identiteit is gecontroleerd toen het document of de BRP-gegevens aan de app werden toegevoegd.",
            holderDocument:
              "Geen gezichtscontrole tijdens de sessie: het gezicht is gecontroleerd toen het document aan de app werd toegevoegd.",
            address:
              "Het geregistreerde adres uit de BRP, gedeeld vanuit de app, in plaats van een adres dat de persoon intypt. Staat het nog niet in de app, dan voegt de persoon het daar eerst toe.",
            noSelfie:
              "Niet gedeeld: de Yivi-app bewaart de selfie en de scores niet na de gezichtsvergelijking.",
            notShared: "Niet gedeeld: dit staat niet in de Yivi-app.",
            bsnBrp: "Het BSN alleen met BRP-gegevens.",
            appPhoto: "De pasfoto uit het document in de app.",
            issuerChecks:
              "De chipcontrole die de uitgever deed toen het document aan de app werd toegevoegd. Met BRP-gegevens geen, want er is geen document.",
            issuerChip:
              "De uitgever deed de chipcontroles toen het document aan de app werd toegevoegd, niet tijdens de sessie.",
            issuerChipFace:
              "De uitgever deed de chip- en gezichtscontroles toen het document aan de app werd toegevoegd, niet tijdens de sessie.",
            digid:
              "Met BRP-gegevens is er geen document: DigiD controleerde de identiteit toen de gegevens werden opgehaald.",
          },
          notReceived: "Je ontvangt niet",
          nothing: "Persoonsgegevens: alleen de uitkomst.",
          onlyAge: "De naam of de geboortedatum: alleen of ze oud genoeg zijn.",
          selfie:
            "De selfie zelf (zet aan onder Bewijs voor je administratie).",
          photos:
            "De foto's van het document (zet aan onder Bewijs voor je administratie).",
          chipPhoto:
            "De foto uit de chip (zet aan onder Bewijs voor je administratie).",
        },
        apps: {
          title: "Apps",
          yiviNoFaceCheck:
            "De Yivi-app doet geen gezichtscontrole tijdens de sessie. Zonder het niveau Substantieel komt een document dat vóór 24 aug 2026 aan de app is toegevoegd er zonder gezichtscontrole door. Kies Substantieel of zet de Yivi-app uit om dat uit te sluiten.",
          yiviCannot: "De Yivi-app geeft je niet: {{items}}.",
          idemCannot: "De Idem-app leest geen BRP-gegevens.",
        },
        strength: {
          title: "Sterkte",
          noneRequired: "Een flow zonder sterkte verplicht niets.",
          required: "Vereist door de sterkte",
          passiveAuth: "De gegevens van de chip zijn echt en ongewijzigd",
          expired: "Verlopen documenten worden geweigerd",
          chipAuth: "De chip is geen kopie",
          faceMatch:
            "Het gezicht komt overeen met de foto in het document ({{threshold}})",
          liveness: "Een levend persoon, geen foto of video",
        },
        threshold: {
          looser: "ruimer · {{value}}",
          standard: "standaard · {{value}}",
          stricter: "strenger · {{value}}",
        },
        person: {
          title: "Wat de persoon doet, en waar de gegevens heen gaan",
        },
        extra: {
          title: "Extra controles",
          hint: "Niet elke organisatie heeft deze nodig. Alleen wat bij je keuzes past wordt getoond.",
        },
        decides: {
          title: "Wie beslist of de controle slaagt",
          auto: "De controles beslissen",
          colleague: "Een collega keurt elke identiteitscontrole goed",
          alsoApproved: "Ook met de hand goedgekeurd: {{items}}",
          items: {
            reviewAddress: "het adres",
            reviewDiploma: "het diploma",
            reviewEmployment: "de werkgeversverklaring",
          },
        },
        documents: {
          title: "Documenten die de persoon mag gebruiken",
          none: "Nog geen",
          issuedBy: "Uitgegeven door: {{countries}}",
        },
        privacy: {
          title: "Privacy",
          retention: "Persoonsgegevens bewaard voor {{keep}}, daarna gewist.",
          bsn: {
            omit: "BSN weggelaten.",
            mask: "Alleen de laatste 3 cijfers van het BSN bewaard.",
            retrieve: "Het volledige BSN bewaard.",
          },
          keepFace: "Gezichtsfoto's bewaard na de vergelijking.",
          dropFace: "Gezichtsfoto's verwijderd na de vergelijking.",
        },
        sending: {
          title: "Versturen",
          api: "Alleen via de API, naar een externe persoon: het verzoek moet de foto bevatten om mee te vergelijken.",
          pagePhoto:
            "Op het scherm of als link. Niet per e-mail: de foto van het document gebeurt op de pagina die de persoon opent.",
          pageStep:
            "Op het scherm of als link. Niet per e-mail: de adres- of uploadstap gebeurt op de pagina die de persoon opent.",
          any: "Op het scherm, als link, of per e-mail.",
          qr: "De QR-code en link blijven {{time}} geldig.",
          qrDefault:
            "De QR-code en link blijven geldig volgens de standaard van de organisatie ({{time}}).",
        },
        default: "Standaard",
        bands: {
          required: "Verplicht door je sterkte",
          choices: "Jouw keuzes",
          settings: "Instellingen",
        },
        explain: {
          title: "Uitleg aan de persoon",
          none: "Niets uit te leggen: je ontvangt alleen de uitkomst.",
        },
      },
      summary: {
        title: "Je flow tot nu toe",
        hint: "Werkt bij terwijl je kiest.",
        journey: "De flow, en waar gegevens heen gaan",
        server: "Business wallet",
        you: "Jij",
        youNote: "Beoordelingen, API en webhook. Gewist na {{keep}}.",
        receive: "Je ontvangt",
        outcome: "De uitkomst, en welke controles slaagden",
        worksIn: "Werkt in",
        strength: "Sterkte",
      },
      apps: {
        browser: "de browser",
        yivi: "de Yivi-app",
        idem: "de Idem-app",
        or: " of ",
      },
      orgDefaultTime: "de standaard van de organisatie",
      errors: {
        name: "Geef de flow een naam.",
        steps: "Vink aan wat je nodig hebt.",
        methodOpen: "Kies hoe de persoon het document laat zien.",
        faceWhereOpen: "Kies waar de selfie wordt gemaakt.",
        appsOpen: "Kies welke apps de persoon mag gebruiken.",
        countriesOpen: "Kies welke landen het document mogen uitgeven.",
        refused:
          "De controledienst weigert deze flow zoals hij nu is. Reden van de dienst: {{reason}}",
        identity:
          "Een diploma of werkgeversverklaring vraagt de naam en geboortedatum: vink Hun naam en documentgegevens aan.",
        assuranceLevel:
          "Deze flow haalt de sterkte die je koos niet: kies een andere onder Sterkte.",
        documentTypes: "Accepteer minstens één document.",
        issuingCountries: "Voeg minstens één land toe, of accepteer elk land.",
        faceMatchThreshold:
          "Kies een drempel voor de gezichtsvergelijking die de sterkte toestaat.",
        ageOver: "Vul een heel aantal jaren in van 1 tot 120.",
        apps: "De Idem-app heeft niets te doen in deze flow: vink hem uit onder Hoe de persoon het doet.",
        appsNeeded:
          "De chip lezen en een selfie in de app vragen een app: vink de Yivi-app, de Idem-app of allebei aan.",
        personalDataYivi:
          "BRP-gegevens deelt alleen de Yivi-app: laat de flow erin lopen, of vink BRP-gegevens uit.",
        personalDataDocument:
          "De Idem-app deelt geen BRP-gegevens: accepteer ook een document, of vink de Idem-app uit.",
        personalDataAge:
          "Met BRP-gegevens en een foto van het document werkt de leeftijdscheck niet: de foto wordt aan de persoon gekoppeld via de geboortedatum, die een leeftijdscheck niet bewaart.",
        noApp:
          "Geen app kan deze flow doen: de chip- en gezichtscontroles vragen de Idem-app, en de Idem-app deelt geen BRP-gegevens. Accepteer ook een document.",
        reasons:
          "Geef voor elk onderdeel dat je nodig hebt een reden, in elke taal.",
      },
    },
    editor: {
      orgDefault: "Standaard van de organisatie",
      steps: {
        minutes_one: "{{count}} minuut",
        minutes_other: "{{count}} minuten",
      },
      documents: {
        title: "Welke documenten",
        hint: "Een document dat niet is aangevinkt wordt geweigerd.",
        types: "Documenttypen",
        passport: "Paspoort",
        identity_card: "Identiteitskaart",
        residence_permit: "Verblijfsvergunning",
        drivers_license: "Nederlands rijbewijs",
        personal_data: "Persoonsgegevens (BRP, met DigiD)",
        personalDataHint:
          "Werkt alleen in de Yivi-app: naam en geboortedatum uit de BRP, geladen met DigiD. Een foto van het document wordt daarmee vergeleken. Met de Idem-app laat de persoon een van de documenttypes hierboven lezen.",
        personalDataLock: "Alleen als onder Apps de Yivi-app is aangevinkt.",
        countries: "Landen van uitgifte",
        any: "Elk land",
        only: "Alleen deze landen",
        add: "Een land toevoegen",
        addPlaceholder: "Een land toevoegen",
        addHint: "Kies uit de lijst van landen die documenten uitgeven.",
        remove: "{{country}} verwijderen",
        removeLabel: "Verwijderen",
      },
      checks: {
        threshold: {
          label: "Drempel voor de gezichtsvergelijking",
          hint: "Hoe goed de selfie moet overeenkomen met de foto op de chip. Een hogere drempel wijst meer look-alikes af, en ook meer echte houders.",
          floor: "Minstens {{min}} voor {{level}}",
          recommended: "De markering bij {{min}} is het aanbevolen minimum.",
          warningLabel: "Onder {{min}} wordt afgeraden",
          warning:
            "Onder {{min}} wordt afgeraden: meer mensen die niet de houder van het document zijn komen erdoor.",
        },
      },
      privacy: {
        retentionSeconds_one: "{{count}} seconde",
        retentionSeconds_other: "{{count}} seconden",
      },
      countries: {
        EUE: "Europese Unie (laissez-passer)",
        GBD: "Burger van een Brits overzees gebiedsdeel",
        GBN: "Brits staatsburger (overzee)",
        GBO: "Brits overzees burger",
        GBP: "Brits beschermd persoon",
        GBS: "Brits onderdaan",
        UNA: "Gespecialiseerd agentschap van de Verenigde Naties",
        UNK: "VN-missie in Kosovo (UNMIK)",
        UNO: "Verenigde Naties",
        XCC: "Caribische Gemeenschap (CARICOM)",
        XES: "Organisatie van Oost-Caribische Staten",
        XMP: "Mercosur",
        XOM: "Soevereine Militaire Orde van Malta",
        XPO: "Interpol",
      },
    },
  },
  reviewLink: {
    reviewingAs: "Je beoordeelt als {{name}} · link geldig tot {{until}}",
    done: "Niets van deze sessie wacht nog op jou. Je kunt deze pagina sluiten.",
    invalid:
      "Deze beoordelingslink is onbekend of verlopen. Vraag een nieuwe aan in je eigen systeem.",
    error: "De beoordeling kon niet worden geladen. Probeer het zo opnieuw.",
  },
  proofLink: {
    notFound: "Deze pagina bestaat niet, of is verwijderd.",
    decline: "Weigeren",
    declineConfirm: {
      title: "Wil je stoppen?",
      message:
        "Je gegevens worden niet gedeeld. Je kunt het later opnieuw proberen.",
      confirm: "Weigeren",
      back: "Ga terug",
    },
    errors: {
      unavailable: "Dit werkt nu niet. Probeer het later opnieuw.",
      sessionOver:
        "Deze sessie is afgelopen. Je kunt het later opnieuw proberen.",
    },
    redirecting: "Je wordt teruggestuurd…",
    poweredBy: "Mogelijk gemaakt door Yivi",
    ended: {
      started_one:
        "De controle is niet binnen {{count}} minuut afgerond, dus er is niets gedeeld met {{name}}.",
      started_other:
        "De controle is niet binnen {{count}} minuten afgerond, dus er is niets gedeeld met {{name}}.",
      timedOut:
        "De controle is niet op tijd afgerond, dus er is niets gedeeld met {{name}}.",
      notStarted:
        "De controle is niet op tijd gestart, dus er is niets gedeeld met {{name}}.",
      retryTitle: "Opnieuw proberen?",
      retryHint: "Je kunt het later opnieuw proberen.",
    },
    dataRequest: {
      data_access: {
        intro:
          "Je vraagt {{organization}} welke gegevens er van je zijn. Bevestig eerst wie je bent.",
        inReview:
          "Je verzoek is ter beoordeling naar {{organization}} gestuurd. Kom later terug op deze pagina om de uitkomst te zien.",
      },
      data_erasure: {
        intro:
          "Je vraagt {{organization}} om je gegevens te verwijderen. Bevestig eerst wie je bent.",
        inReview:
          "Je verzoek is ter beoordeling naar {{organization}} gestuurd. Kom later terug op deze pagina om de uitkomst te zien.",
      },
      erased: "Je gegevens zijn verwijderd.",
      erasedPartly_one:
        "We hebben de gegevens verwijderd die we met zekerheid aan jou konden koppelen. {{count}} eerder verzoek konden we niet met zekerheid aan jou koppelen. Dat is bewaard en wordt verwijderd zodra de bewaartermijn van {{organization}} verloopt.",
      erasedPartly_other:
        "We hebben de gegevens verwijderd die we met zekerheid aan jou konden koppelen. {{count}} eerdere verzoeken konden we niet met zekerheid aan jou koppelen. Die zijn bewaard en worden verwijderd zodra de bewaartermijn van {{organization}} verloopt.",
      keptByLaw_one:
        "{{count}} identiteitscontrole wordt bewaard tot {{date}}, omdat {{organization}} die volgens de wet moet bewaren. Daarna wordt ze verwijderd.",
      keptByLaw_other:
        "{{count}} identiteitscontroles worden bewaard tot {{date}}, omdat {{organization}} die volgens de wet moet bewaren. Daarna worden ze verwijderd.",
      refused: {
        reviewer:
          "{{organization}} heeft je verzoek geweigerd. Neem contact met hen op als je wilt weten waarom.",
        lapsed:
          "{{organization}} heeft je verzoek niet binnen een maand beantwoord. Je kunt een nieuw verzoek doen.",
        paused:
          "{{organization}} kon je verzoek nu niet behandelen. Probeer het later opnieuw.",
        law: "{{organization}} moet je gegevens volgens de wet bewaren, daarom zijn ze niet verwijderd.",
      },
      download: "Mijn gegevens downloaden",
      downloadUntil: "Beschikbaar tot {{date}}.",
      downloadExpired: "De download is niet meer beschikbaar.",
    },
  },
  vog: {
    title: "Dien je VOG in",
    subtitle:
      "{{org}} vraagt leden om een geldige Verklaring Omtrent het Gedrag (VOG).",
    loading: "Je VOG-inzending wordt geopend…",
    forEmail: "Voor {{email}}",
    completing: "Wordt vastgelegd…",
    submitError: "Kon je VOG niet controleren: {{message}}",
    linkNotFoundTitle: "Deze link werkt niet meer",
    linkNotFoundBody:
      "VOG-links verlopen, een nieuwere link vervangt een oudere, en een link werkt niet meer zodra er een geldige VOG is vastgelegd. Vraag een beheerder van de organisatie om een nieuwe link, of start hem vanuit de wallet.",
    errorTitle: "Kon deze link niet openen",
    errorBody: "{{message}}",
    doneHint:
      "{{org}} heeft de uitkomst vastgelegd. Je kunt deze pagina sluiten of naar de wallet gaan.",
    goToApp: "Naar de wallet",
    identity: {
      heading: "Bevestig eerst je identiteit",
      hint: "Een VOG-controle vergelijkt de naam en geboortedatum op het document met je identiteit, en {{org}} heeft nog geen geverifieerde identiteit van je. Scan de code met je wallet om te bevestigen wie je bent; daarna kun je direct je VOG uploaden.",
      start: "Mijn identiteit bevestigen",
      combinedHeading: "Of doe beide in één keer",
      combinedHint:
        "{{org}} accepteert ook de pbdf.vog-credential. Deel je identiteit en je VOG vanuit je wallet in één scan.",
      combinedStart: "Identiteit bevestigen en VOG delen",
      combinedDone: "Je identiteit is bevestigd en je VOG is gecontroleerd",
    },
    upload: {
      heading: "Upload je VOG",
      hint: "Live gecontroleerd bij validatie.nl en vergeleken met je vastgelegde identiteit. De PDF zelf wordt nooit opgeslagen - alleen de uitkomst.",
      chooseFile: "Kies een PDF",
      uploading: "Je VOG wordt gecontroleerd…",
    },
    credential: {
      heading: "Of deel hem vanuit je wallet",
      hint: "{{org}} accepteert ook de pbdf.vog-credential. Deze wordt uitgegeven door Stichting Privacy by Design over een VOG die zij bij uitgifte hebben gevalideerd, geen actuele verklaring van Justis.",
      start: "Delen vanuit wallet",
    },
    result: {
      valid: "Je VOG is geldig.",
      rejected:
        "Dit document kon niet worden gevalideerd als geldige, actuele VOG.",
      mismatch:
        "De naam of geboortedatum op deze VOG komt niet overeen met je vastgelegde identiteit.",
      insufficientScope: "Deze VOG dekt niet alles wat {{org}} vereist.",
      tooOld: "Deze VOG is ouder dan {{org}} accepteert.",
    },
    banner: {
      none: "{{org}} vraagt een VOG (Verklaring Omtrent het Gedrag) van je.",
      expiring: "Je VOG voor {{org}} verloopt op {{date}}.",
      expired: "Je VOG voor {{org}} is verlopen op {{date}}.",
      rejected: "Je laatste VOG-inzending voor {{org}} is niet geaccepteerd.",
      recheckRequired:
        "De VOG-vereisten van {{org}} zijn gewijzigd; dien een nieuwe VOG in.",
      requested: "{{org}} heeft je gevraagd een VOG in te dienen.",
      action: "VOG indienen",
      error: "Kon je VOG-link niet openen: {{message}}",
    },
  },
  dashboard: {
    greeting: {
      morning: "Goedemorgen, {{name}}",
      afternoon: "Goedemiddag, {{name}}",
      evening: "Goedenavond, {{name}}",
    },
    viewMembers: "Leden bekijken",
    todo: {
      title: "Te doen",
      hint: "Wat in de Business Wallet jouw aandacht vraagt.",
      empty: "Er is nu niets dat jouw aandacht vraagt.",
      error: "Kon ledeninzichten niet laden: {{message}}",
      reviews_one: "{{number}} verzoek wacht op jouw besluit",
      reviews_other: "{{number}} verzoeken wachten op jouw besluit",
      reviewsDetail:
        "Identiteitscontroles en gegevensverzoeken waarover een persoon moet beslissen.",
      openReviews: "Beoordelingen openen",
      notIdentified_one: "{{count}} lid heeft zich niet geïdentificeerd",
      notIdentified_other: "{{count}} leden hebben zich niet geïdentificeerd",
      notIdentifiedDetail:
        "Leden moeten zich identificeren voordat ze namens {{org}} kunnen handelen.",
      vogAttention_one: "{{count}} lid heeft een VOG die aandacht vraagt",
      vogAttention_other: "{{count}} leden hebben een VOG die aandacht vraagt",
      vogAttentionDetail:
        "Ontbreekt, gevraagd, afgewezen, verlopen of opnieuw nodig.",
    },
    waiting: {
      title: "Wachten op anderen",
      hint: "Er is nog niets dat jij hoeft te doen.",
      empty: "Je wacht op niemand.",
      unfinished_one: "{{number}} identiteitscontrole niet afgerond",
      unfinished_other: "{{number}} identiteitscontroles niet afgerond",
      unfinishedDetail: "De mensen hebben ze nog niet afgerond.",
      forAdmin_one: "{{number}} verzoek wacht op een beheerder",
      forAdmin_other: "{{number}} verzoeken wachten op een beheerder",
      forAdminDetail: "Een beheerder moet erover beslissen.",
      openOverview: "Overzicht openen",
    },
    orgDetails:
      "Organisatiegegevens, KVK-nummer en digitaal adres staan bij <settings>Instellingen › Organisatie</settings>.",
  },
  access: {
    notMember: "Je bent geen lid van deze organisatie.",
    notExist: "Deze organisatie bestaat niet.",
  },
  privacy: {
    loadError:
      "De privacyverklaring kon niet worden geladen. Probeer het zo opnieuw.",
    link: "Privacyverklaring",
  },
  ownDocumentScan: {
    title: "Fotografeer je document",
    front:
      "Houd de voorkant van je document binnen het kader. Bij een paspoort is dat de pagina met je foto.",
    back: "Draai het document nu om en fotografeer de andere kant. Bij een Nederlands paspoort is dat de pagina met je BSN.",
    take: "Foto maken",
    upload: "Liever een foto uploaden",
    uploadOnly: "Kies een foto",
    noCamera:
      "De camera kan hier niet worden gebruikt. Sta de camera toe, of kies een foto van het document.",
    reading: "Het document wordt gelezen…",
    loading: "Laden…",
    done: "De foto’s zijn gemaakt. Je kunt verdergaan.",
    noDocument:
      "Er is geen document gevonden op de foto. Zorg dat het hele document in beeld is, scherp en zonder schittering, en probeer het opnieuw.",
    failed: "Het document kon niet worden gelezen. Deze scan is beëindigd.",
    notFound: "Deze scan bestaat niet of is verlopen. Start de scan opnieuw.",
    error: "De foto kon nu niet worden gelezen. Probeer het opnieuw.",
    video: "Camerabeeld",
    stepFront: "Voorkant",
    stepBack: "Andere kant",
  },
  notFound: {
    title: "Pagina niet gevonden",
    body: "De pagina die je zoekt bestaat niet of is mogelijk verplaatst.",
    home: "Terug naar home",
    back: "Ga terug",
  },
  error: {
    title: "Er is iets misgegaan",
    body: "Er is een onverwachte fout opgetreden. Herlaad de pagina of ga terug naar home.",
    reload: "Pagina herladen",
    home: "Terug naar home",
  },
  toasts: {
    attestationHeldRecheckedSame:
      "Status opnieuw gecontroleerd: deze credential is ongewijzigd",
    attestationHeldRechecked:
      "Status opnieuw gecontroleerd: deze credential is veranderd",
    dismiss: "Sluiten",
    error: "Er is iets misgegaan. Probeer het opnieuw.",
    walletNotActive:
      "Deze wallet is geschorst of ingetrokken. Je kunt alles nog lezen en exporteren, maar er kan niets worden gewijzigd.",
    invitationSent: "Uitnodiging verstuurd",
    invitationResent: "Uitnodiging opnieuw verstuurd",
    invitationRevoked: "Uitnodiging ingetrokken",
    memberUpdated: "Lid bijgewerkt",
    memberRemoved: "Lid verwijderd",
    identitySettingsSaved: "Instellingen voor heridentificatie opgeslagen",
    identificationRequested_one: "Identificatie aangevraagd",
    identificationRequested_other:
      "Identificatie aangevraagd bij {{count}} leden",
    screeningSettingsSaved: "VOG-screeninginstellingen opgeslagen",
    vogRequested_one: "VOG aangevraagd",
    vogRequested_other: "VOG aangevraagd bij {{count}} leden",
    organizationUpdated: "Organisatie bijgewerkt",
    organizationDeleted: "Organisatie verwijderd",
    testModeOn: "{{name}} staat nu in testmodus",
    testModeOff: "{{name}} is nu live",
    departmentAdded: "Afdeling toegevoegd",
    departmentRenamed: "Afdeling hernoemd",
    departmentDeleted: "Afdeling verwijderd",
    mandateGranted: "Mandaat verleend",
    euPoaIssued_one: "EU-volmacht uitgegeven",
    euPoaIssued_other: "{{count}} EU-volmachten uitgegeven",
    euPoaPartlyIssued:
      "Niet uitgegeven: {{powers}}. De andere bevoegdheden zijn wel uitgegeven; geef deze opnieuw uit.",
    mandateRevoked_one: "Mandaat ingetrokken",
    mandateRevoked_other: "{{count}} mandaten ingetrokken",
    mandateRevocationScheduled_one: "Intrekking ingepland",
    mandateRevocationScheduled_other:
      "Intrekking ingepland, {{count}} mandaten geraakt",
    qerdsMessageSent: "Bericht verstuurd",
    qerdsInboxChecked_one: "{{count}} nieuw bericht ontvangen",
    qerdsInboxChecked_other: "{{count}} nieuwe berichten ontvangen",
    qerdsContactAdded: "Contact toegevoegd",
    qerdsContactDeleted: "Contact verwijderd",
    postguardKeySaved: "API-sleutel opgeslagen",
    postguardKeyRemoved: "API-sleutel verwijderd",
    postguardEncryptionKeySaved: "Versleutelingssleutel opgeslagen",
    postguardEncryptionKeyRemoved: "Versleutelingssleutel verwijderd",
    postguardFileSent: "Versleuteld bestand verstuurd",
    postguardNotificationsSaved: "Notificatie-instellingen opgeslagen",
    attestationSchemaCreated: "Schema aangemaakt",
    attestationRulebookImported: "Rulebook geïmporteerd",
    attestationSchemaUpdated: "Schema bijgewerkt",
    attestationSchemaDeleted: "Schema verwijderd",
    attestationTemplateCreated: "Sjabloon aangemaakt",
    attestationTemplateUpdated: "Sjabloon bijgewerkt",
    attestationTemplateDeleted: "Sjabloon verwijderd",
    verificationTemplateCreated: "Controlesjabloon aangemaakt",
    verificationTemplateDeleted: "Controlesjabloon verwijderd",
    attestationKeyCreated: "Sleutel toegevoegd",
    attestationHeldDeleted: "Credential verwijderd",
    attestationKeySuspended: "Sleutel opgeschort",
    attestationKeyRevoked: "Sleutel ingetrokken",
    attestationIssued: "Attestatie uitgegeven",
    attestationRevoked: "Attestatie ingetrokken",
    attestationOfferCancelled: "Aanbod geannuleerd",
    credentialOfferAccepted: "Credential toegevoegd aan de wallet",
    credentialOfferDeclined: "Aanbod geweigerd",
    credentialOfferUsed:
      "Dit aanbod kan niet meer worden geaccepteerd. Vraag de afzender om een nieuw aanbod.",
    credentialRequestSent: "Gegevensverzoek verstuurd",
    requestTemplateSaved: "Sjabloon opgeslagen",
    requestTemplateDeleted: "Sjabloon verwijderd",
    credentialRequestApproved: "Gegevens gedeeld",
    credentialRequestDeclined: "Verzoek geweigerd",
    emailSettingsSaved: "E-mailinstellingen opgeslagen",
    emailTestSent: "Test-e-mail verstuurd",
    slackSettingsSaved: "Slack-instellingen opgeslagen",
    slackTestSent: "Testnotificatie verstuurd",
    teamsSettingsSaved: "Microsoft Teams-instellingen opgeslagen",
    teamsTestSent: "Testnotificatie verstuurd",
    cscSettingsSaved: "Instellingen ondertekenprovider opgeslagen",
    identityProofingFlowCreated: "Flow aangemaakt",
    identityProofingFlowsSaved: "Beschikbare flows opgeslagen",
    identityProofingFlowVersionSaved: "Versie {{version}} opgeslagen en actief",
    identityProofingFlowVersionActivated: "Versie {{version}} is actief",
    identityProofingMailNotSent:
      "Verzoek aangemaakt, maar de mail kon niet verstuurd worden. Controleer de mailinstellingen van deze organisatie.",
    identityProofingRequestSent: "Verzoek verstuurd",
    identityProofingSettingsSaved: "Instellingen opgeslagen",
    identityProofingBrandingSaved: "Huisstijl opgeslagen",
    identityProofingBrandSaved: "Merk opgeslagen",
    identityProofingBrandRemoved: "Merk verwijderd",
    identityProofingHostedSettingsSaved:
      "Instellingen van de gehoste pagina opgeslagen",
    identityProofingApiKeyRevoked: "API-token ingetrokken",
    identityProofingWebhookSaved: "Webhook opgeslagen",
    identityProofingWebhookRemoved: "Webhook verwijderd",
    identityProofingWebhookTestQueued: "Testbericht in de wachtrij",
    notificationSettingsSaved: "Notificatie-instellingen opgeslagen",
    provisioningSettingsSaved:
      "Instellingen voor directorysynchronisatie opgeslagen",
    provisioningSyncCompleted: "Directorysynchronisatie voltooid",
    mailTemplateSaved: "E-mailtekst opgeslagen",
    mailTemplateReset: "E-mailtekst teruggezet naar de standaard",
    issuerSettingsSaved: "Uitgever-instellingen opgeslagen",
    onboardingAttestationsUpdated: "Onboarding-attestaties bijgewerkt",
    wscaActivated: "Houder-wallet geactiveerd",
    wscaRotated: "Wallet-geheim geroteerd",
    walletUnitRevoked: "Wallet-unit ingetrokken",
    walletUnitActivated: "Nieuwe wallet-unit geactiveerd",
    themeSaved: "Wallet-thema bijgewerkt",
    avatarSaved: "Profielfoto opgeslagen",
    avatarRemoved: "Profielfoto verwijderd",
  },
  members: {
    title: "Leden",
    subtitle: "Leden van de organisatie",
    count_one: "{{count}} lid",
    count_other: "{{count}} leden",
    invite: "Lid uitnodigen",
    adminOnly: "Alleen organisatiebeheerders kunnen leden bekijken.",
    loadError: "Leden laden mislukt: {{message}}",
    columns: {
      member: "Lid",
      status: "Status",
      vog: "VOG",
      actions: "Acties",
    },
    unassigned: "—",
    active: "Actief",
    pending: "In afwachting",
    verified: "Geverifieerd",
    verifiedOn: "Geverifieerd op {{date}}",
    identity: {
      never: "Nooit geïdentificeerd",
      verified: "Geïdentificeerd",
      dueSoon: "Binnenkort verlopen",
      overdue: "Verlopen",
      requested: "Aangevraagd",
      dueOn: "Heridentificeren vóór {{date}}",
      requestedOn: "Aangevraagd op {{date}}",
      neverHint:
        "Dit lid heeft zijn identiteit niet meer bewezen sinds deze functie live is.",
    },
    vog: {
      notRequired: "Geen VOG vereist",
      none: "VOG vereist",
      valid: "VOG geldig",
      expiring: "VOG verloopt binnenkort",
      expired: "VOG verlopen",
      rejected: "VOG afgewezen",
      recheckRequired: "VOG-hercontrole vereist",
      requested: "VOG aangevraagd",
      validUntil: "Geldig tot {{date}}",
      expiredOn: "Verlopen op {{date}}",
      requestedOn: "Aangevraagd op {{date}}",
    },
    memberType: {
      employee: "Medewerker",
      external: "Extern",
    },
    select: "{{name}} selecteren",
    selectAll: "Alle leden op deze pagina selecteren",
    selectedCount_one: "{{count}} geselecteerd",
    selectedCount_other: "{{count}} geselecteerd",
    clearSelection: "Selectie wissen",
    requestIdentification: "Identificatie aanvragen",
    requestVog: "VOG aanvragen",
    resend: "Opnieuw versturen",
    revoke: "Intrekken",
    search: "Zoek op naam, e-mail, rol, afdeling…",
    reset: "Herstellen",
    summary: "{{active}} actief · {{pending}} in afwachting",
    results_one: "{{count}} resultaat",
    results_other: "{{count}} resultaten",
    filters: {
      all: "Alle",
      active: "Actief",
      pending: "In afwachting",
    },
    empty: "Nog geen leden.",
    noMatch: "Geen leden komen overeen met je zoekopdracht.",
    pager: {
      page: "Pagina {{page}} van {{pages}}",
      previous: "Vorige",
      next: "Volgende",
    },
  },
  auditLog: {
    title: "Auditlogboek",
    subtitle:
      "Elke uitgifte, vrijgave, ondertekening en configuratiewijziging wordt vastgelegd.",
    filter: "Filteren",
    export: "Exporteren",
    detailHidden:
      "Je ziet wijzigingen in de instellingen van de organisatie. Wie iets deed, wat er veranderde en alles over personen zien alleen beheerders.",
    hiddenActor: "Verborgen",
    loadError: "Auditlogboek laden mislukt: {{message}}",
    loadMore: "Meer laden",
    empty: "Er is nog geen activiteit vastgelegd.",
    system: "Systeem",
    apiKeyActor: "API-token {{prefix}}…",
    hostedLinkActor: "Persoon, via een gehoste link",
    reviewLinkActor: "Beoordelingslink van API-token {{prefix}}…",
    adminActor: "Een beheerder",
    columns: {
      when: "Wanneer",
      actor: "Actor",
      action: "Actie",
      target: "Doel",
      subject: "Onderwerp",
      details: "Details",
    },
    noSubject: "—",
    detailsToggle: "Details van {{action}} op {{when}}",
    noDetails: "Er zijn geen verdere details vastgelegd.",
    fields: {
      method: "Methode",
      assuranceLevel: "Betrouwbaarheid",
      eidasLevel: "eIDAS-niveau",
      errorCode: "Reden",
      ipsStatus: "Status bij verificatiedienst",
    },
    targets: {
      organization: "Organisatie",
      export: "Gegevensexport",
      member: "Lid",
      department: "Afdeling",
      mandate: "Mandaat",
      user: "Gebruiker",
      qerdsMessage: "Beveiligd bericht",
      qerdsAddress: "Digitaal adres",
      qerdsContact: "Contact",
      walletInstance: "Wallet",
      walletUnit: "Wallet-unit",
      wscaAccount: "Houder-wallet",
      walletRepresentation: "Vertegenwoordiging",
      kvkRegistration: "KVK-registratie",
      postguardKey: "PostGuard API-sleutel",
      postguardEncryptionKey: "PostGuard-encryptiesleutel",
      postguardFile: "PostGuard-bestand",
      postguardSettings: "PostGuard-instellingen",
      attestationSchema: "Attestatieschema",
      attestationTemplate: "Attestatiesjabloon",
      issuedAttestation: "Uitgegeven attestatie",
      attestationKey: "Attestatiesleutel",
      heldAttestation: "Ontvangen credential",
      credentialOffer: "Binnengekomen credentialaanbod",
      orgEmailSettings: "E-mailinstellingen",
      orgEmailTemplate: "E-mailtekst",
      orgIssuerSettings: "Uitgever-instellingen",
      orgThemeSettings: "Thema-instellingen",
      orgOnboardingAttestations: "Onboarding-attestaties",
      orgNotificationSettings: "Notificatie-instellingen",
      orgIdentitySettings: "Instellingen voor heridentificatie",
      orgScreeningSettings: "VOG-screeninginstellingen",
      orgSlackSettings: "Slack-instellingen",
      orgTeamsSettings: "Microsoft Teams-instellingen",
      orgProvisioningSettings: "Provisioning-instellingen",
      orgCscSettings: "Instellingen ondertekenprovider",
      signingCredentials: "Ondertekencredential",
      signingRequests: "Ondertekenverzoek",
      presentationTransaction: "Presentatieverzoek",
      outboundPresentationRequest: "Gegevensverzoek",
      verificationTemplate: "Controlesjabloon",
      verificationSession: "Controle",
      presentationRequestTemplate: "Sjabloon voor gegevensverzoek",
      orgIdentityProofingSettings: "Instellingen identiteitsverificatie",
      identityProofingFlow: "Identiteitsverificatieflow",
      identityProofingBrand: "Merk voor identiteitsverificatie",
      identityProofingRequest: "Identiteitsverificatieverzoek",
      identityProofingCustomer: "Identiteitsverificatieklant",
    },
    actions: {
      attestationHeldReceived: "Credential ontvangen",
      attestationHeldStatusChanged:
        "Status van credential gewijzigd bij de uitgever",
      orgCreated: "Organisatie aangemaakt",
      orgUpdated: "Organisatie bijgewerkt",
      orgDeleted: "Organisatie verwijderd",
      exportRequested: "Organisatiegegevens geëxporteerd",
      orgTestModeChanged: "Testmodus gewijzigd",
      memberInvited: "Lid uitgenodigd",
      inviteResent: "Uitnodiging opnieuw verstuurd",
      inviteRevoked: "Uitnodiging ingetrokken",
      inviteUpdated: "Uitnodiging bijgewerkt",
      inviteAccepted: "Uitnodiging geaccepteerd",
      acceptRejected: "Acceptatiepoging afgewezen",
      inviteDeclined: "Uitnodiging geweigerd",
      memberRevoked: "Lidmaatschap ingetrokken",
      roleChanged: "Rol gewijzigd",
      inviteExpired: "Uitnodiging verlopen",
      memberTypeChanged: "Type lid gewijzigd",
      reviewRightChanged: "Recht om te beoordelen gewijzigd",
      identityRequested: "Identificatie aangevraagd",
      identityReverified: "Identiteit opnieuw bevestigd",
      identityReverifyRejected: "Heridentificatiepoging afgewezen",
      identityReminderSent: "Identiteitsherinnering verstuurd",
      identityOverdue: "Identiteitsbevestiging verlopen",
      identitySettingsUpdated: "Instellingen voor heridentificatie bijgewerkt",
      vogRequested: "VOG aangevraagd",
      vogChecked: "VOG geslaagd",
      vogRejected: "VOG afgewezen",
      vogMismatch: "VOG identiteit komt niet overeen",
      vogInsufficientScope: "VOG mist vereiste codes",
      vogReminderSent: "VOG-herinnering verstuurd",
      vogExpired: "VOG verlopen",
      screeningSettingsUpdated: "VOG-screeninginstellingen bijgewerkt",
      mandateGranted: "Mandaat verleend",
      mandateRevoked: "Mandaat ingetrokken",
      deptCreated: "Afdeling aangemaakt",
      deptUpdated: "Afdeling bijgewerkt",
      deptDeleted: "Afdeling verwijderd",
      identityChanged: "Identiteit gewijzigd",
      identityReviewRequired: "Identiteitscontrole vereist",
      identityReviewApproved: "Identiteitscontrole goedgekeurd",
      identityReviewRejected: "Identiteitscontrole afgewezen",
      userPurged: "Gebruiker gewist",
      qerdsMessageSent: "Beveiligd bericht verstuurd",
      qerdsMessageReceived: "Beveiligd bericht ontvangen",
      qerdsMessageRead: "Beveiligd bericht geopend",
      qerdsAddressProvisioned: "Digitaal adres aangemaakt",
      qerdsAddressDefaultChanged: "Standaardadres gewijzigd",
      qerdsAddressDeleted: "Digitaal adres verwijderd",
      qerdsContactAdded: "Contact toegevoegd",
      qerdsContactDeleted: "Contact verwijderd",
      postguardKeySet: "PostGuard API-sleutel ingesteld",
      postguardKeyRemoved: "PostGuard API-sleutel verwijderd",
      postguardEncryptionKeySet: "PostGuard-encryptiesleutel ingesteld",
      postguardEncryptionKeyRemoved: "PostGuard-encryptiesleutel verwijderd",
      postguardFileSent: "Versleuteld bestand verstuurd",
      postguardNotificationDeliverySet:
        "Notificaties voor ontvangers ingesteld",
      walletOpened: "Wallet geopend",
      walletBootstrapped: "Wallet geïnitialiseerd",
      walletSuspended: "Wallet opgeschort",
      walletResumed: "Wallet hervat",
      walletRevoked: "Wallet ingetrokken",
      representationClaimed: "Vertegenwoordiging geclaimd",
      representationRevoked: "Vertegenwoordiging ingetrokken",
      walletUnitActivated: "Wallet-unit geactiveerd",
      walletUnitRevoked: "Wallet-unit ingetrokken",
      wscaAccountActivated: "Houder-wallet geactiveerd",
      wscaAccountRotated: "Wallet-geheim geroteerd",
      kvkRegistrationValidated: "KVK-registratie gevalideerd",
      kvkRegistrationNotValidated: "KVK-registratie afgewezen",
      kvkRegistrationDeclared:
        "Bedrijf geregistreerd zoals opgegeven, niet bij KVK gecontroleerd",
      attestationSchemaCreated: "Attestatieschema aangemaakt",
      attestationSchemaUpdated: "Attestatieschema bijgewerkt",
      attestationSchemaDeleted: "Attestatieschema verwijderd",
      attestationTemplateCreated: "Attestatiesjabloon aangemaakt",
      attestationTemplateUpdated: "Attestatiesjabloon bijgewerkt",
      attestationTemplateDeleted: "Attestatiesjabloon verwijderd",
      attestationIssued: "Attestatie uitgegeven",
      attestationClaimed: "Attestatie geclaimd",
      attestationRevoked: "Attestatie ingetrokken",
      attestationOfferCancelled: "Attestatieaanbod geannuleerd",
      attestationDeclined: "Ontvanger heeft een attestatieaanbod geweigerd",
      attestationKeyAdded: "Attestatiesleutel toegevoegd",
      attestationKeySuspended: "Attestatiesleutel opgeschort",
      attestationKeyRevoked: "Attestatiesleutel ingetrokken",
      attestationHeldDeleted: "Ontvangen credential verwijderd",
      attestationOfferAccepted: "Binnengekomen credentialaanbod geaccepteerd",
      attestationOfferDeclined: "Binnengekomen credentialaanbod geweigerd",
      attestationOfferFailed:
        "Binnengekomen credentialaanbod kon niet meer worden geaccepteerd",
      emailSettingsUpdated: "E-mailinstellingen bijgewerkt",
      emailTemplateUpdated: "E-mailtekst bijgewerkt",
      emailTemplateReset: "E-mailtekst teruggezet naar de standaard",
      issuerSettingsUpdated: "Uitgever-instellingen bijgewerkt",
      themeSettingsUpdated: "Thema-instellingen bijgewerkt",
      onboardingSettingsUpdated: "Onboarding-attestaties bijgewerkt",
      notificationSettingsUpdated: "Notificatie-instellingen bijgewerkt",
      slackSettingsUpdated: "Slack-instellingen bijgewerkt",
      teamsSettingsUpdated: "Microsoft Teams-instellingen bijgewerkt",
      provisioningSettingsUpdated: "Provisioning-instellingen bijgewerkt",
      cscSettingsUpdated: "Instellingen ondertekenprovider bijgewerkt",
      signingCredentialLinked: "Ondertekencredential gekoppeld",
      signingRequested: "Documenthandtekening aangevraagd",
      signingSigned: "Document ondertekend",
      signingCompleted: "Documenthandtekening voltooid",
      signingDelivered: "Ondertekend document bezorgd",
      signingFailed: "Documenthandtekening mislukt",
      signingDeclined: "Ondertekening geweigerd",
      signingReminded: "Ondertekenaars van een document herinnerd",
      presentationRequested: "Presentatieverzoek ontvangen",
      presentationOrgSelected: "Organisatie gekozen voor een presentatie",
      presentationCompleted: "Presentatie verstuurd",
      presentationDenied: "Presentatieverzoek afgewezen",
      presentationExpired: "Presentatieverzoek verlopen",
      presentationRequestReceived: "Presentatieverzoek via QERDS ontvangen",
      presentationRequestSent: "Gegevens bij een organisatie opgevraagd",
      presentationRequestTemplateCreated:
        "Sjabloon voor gegevensverzoek opgeslagen",
      presentationRequestTemplateDeleted:
        "Sjabloon voor gegevensverzoek verwijderd",
      presentationResponseReceived: "Antwoord op een gegevensverzoek ontvangen",
      presentationRequestFailed: "Gegevensverzoek mislukt",
      verificationTemplateCreated: "Controlesjabloon aangemaakt",
      verificationTemplateDeleted: "Controlesjabloon verwijderd",
      verificationStarted: "Controle gestart",
      verificationCompleted: "Controle afgerond",
      identityProofingFlowCreated: "Identiteitsverificatieflow aangemaakt",
      identityProofingFlowsConfigured:
        "Voor leden beschikbare identiteitsverificatieflows gewijzigd",
      identityProofingFlowVersionCreated:
        "Nieuwe versie van een identiteitsverificatieflow opgeslagen",
      identityProofingFlowVersionActivated:
        "Versie van een identiteitsverificatieflow geactiveerd",
      identityProofingRequested: "Identiteitsverificatieverzoek verstuurd",
      identityProofingSessionCreated: "Identiteitsverificatiesessie aangemaakt",
      identityProofingSessionStarted: "Identiteitsverificatie gestart",
      identityProofingSessionHandover:
        "Nieuwe code voor identiteitsverificatie uitgegeven",
      identityProofingDocumentScanStarted: "Documentscan gestart",
      identityProofingDocumentScanFailed: "Documentscan zonder pogingen over",
      identityProofingSessionEnded:
        "Identiteitsverificatiesessie onafgerond beëindigd",
      identityProofingSessionCancelled:
        "Identiteitsverificatiesessie geannuleerd",
      identityProofingSessionPurged: "Identiteitsverificatiesessie gewist",
      identityProofingResultRead: "Resultaat identiteitsverificatie gelezen",
      identityProofingDeviceClaimed:
        "Apparaat nam identiteitsverificatie-sessie over",
      identityProofingDeviceHandedOver:
        "Identiteitsverificatie-sessie overgedragen aan ander apparaat",
      identityProofingHandoverIssued:
        "Overdracht naar ander apparaat aangeboden",
      identityProofingHandoverClaimFailed:
        "Overdracht naar ander apparaat geweigerd",
      identityProofingAccessDenied:
        "Apparaat geweigerd voor identiteitsverificatie-sessie",
      identityProofingApproved: "Identiteit geverifieerd",
      identityProofingRejected: "Identiteitsverificatie afgewezen",
      identityProofingNeedsReview:
        "Identiteitsverificatie moet beoordeeld worden",
      identityProofingReviewDecided:
        "Beoordeling identiteitsverificatie genomen",
      identityProofingDataExported: "Gegevens van verzoek gedownload",
      identityProofingFlowKindConfigured: "Type verificatieflow ingesteld",
      identityProofingCustomerCreated: "Identiteitsverificatieklant toegevoegd",
      identityProofingCustomerUpdated: "Identiteitsverificatieklant bijgewerkt",
      identityProofingCustomerFlowsConfigured:
        "Aan een klant toegewezen identiteitsverificatieflows gewijzigd",
      identityProofingCustomerRemoved: "Identiteitsverificatieklant verwijderd",
      identityProofingSettingsUpdated:
        "Instellingen voor identiteitsverificatie bijgewerkt",
      identityProofingApiKeyCreated: "API-token aangemaakt",
      identityProofingApiKeyRevoked: "API-token ingetrokken",
      identityProofingApiKeyRevealed: "API-token getoond",
      identityProofingWebhookConfigured: "Webhook-endpoint ingesteld",
      identityProofingWebhookSecretRotated: "Webhookgeheim vernieuwd",
      identityProofingWebhookRemoved: "Webhook-endpoint verwijderd",
      identityProofingPaused: "Identiteitsverificatie gepauzeerd",
      identityProofingFlowHostedConfigured:
        "Gehoste pagina van een flow gewijzigd",
      identityProofingFlowBrandingConfigured:
        "Huisstijl van een flow gewijzigd",
      identityProofingFlowBrandConfigured: "Merk van een flow gewijzigd",
      identityProofingBrandCreated: "Merk toegevoegd",
      identityProofingBrandUpdated: "Merk gewijzigd",
      identityProofingBrandRemoved: "Merk verwijderd",
      identityProofingFlowDiplomasConfigured:
        "Gewijzigd of een flow om diploma's vraagt",
      identityProofingDiplomaAdded: "Diploma toegevoegd",
      identityProofingDiplomaRejected: "Diploma geweigerd",
      identityProofingFlowAddressConfigured:
        "Gewijzigd of een flow om het adres vraagt",
      identityProofingAddressAdded: "Adres ingevuld",
      identityProofingAddressReviewed: "Adres beoordeeld",
      identityProofingReviewItemDecided: "Beoordeling afgerond",
      identityProofingReviewLinkCreated: "Beoordelingslink gemaakt",
      identityProofingFlowEmploymentConfigured:
        "Gewijzigd of een flow om het Verzekeringsbericht vraagt",
      identityProofingEmploymentAdded: "Verzekeringsbericht toegevoegd",
      identityProofingEmploymentRejected: "Verzekeringsbericht geweigerd",
      identityProofingDocumentUnchecked:
        "Document bewaard waarvan het zegel niet gecontroleerd kon worden",
      identityProofingResumed: "Identiteitsverificatie hervat",
      provisioningRunCompleted: "Gebruikers gesynchroniseerd uit de directory",
      provisioningRunFailed: "Directorysynchronisatie mislukt",
    },
  },
  memberInvite: {
    title: "Lid uitnodigen",
    subtitle:
      "Verstuur een Yivi-onboardinglink. Het lid koppelt zijn persoonlijke Yivi-wallet aan de organisatie.",
    send: "Uitnodiging versturen",
    sending: "Versturen…",
    alreadyMember: "Die persoon is al lid van deze organisatie.",
    alreadyInvited: "Die persoon is al uitgenodigd voor deze organisatie.",
    error: "Lid uitnodigen mislukt: {{message}}",
    givenNamesRequired: "Voer de voornamen van het lid in.",
    lastNameRequired: "Voer de achternaam van het lid in.",
    emailRequired: "Voer een e-mailadres in.",
    emailInvalid: "Voer een geldig e-mailadres in.",
    howTo: "Hoe uitnodigen",
    modes: {
      email: "E-mail",
      link: "Deelbare link",
      bulk: "Bulk-CSV",
    },
    recipient: "Ontvanger",
    groupContact: "Contactgegevens",
    groupRoleDept: "Rol & afdeling",
    givenNames: "Voornamen",
    lastName: "Achternaam",
    email: "E-mailadres",
    selectDepartment: "Selecteer afdeling",
    roleMember: "Lid",
    roleAdmin: "Beheerder",
    memberType: "Type lid",
    memberTypeEmployee: "Medewerker",
    memberTypeExternal: "Extern",
    memberTypeHint:
      "Voor externen (zzp'ers, uitzendkrachten en partnermedewerkers) kun je een kortere heridentificatietermijn instellen dan voor medewerkers.",
    externalOrganisation: "Werkt voor",
    externalOrganisationPlaceholder: "bijv. Contractors BV",
    attestations:
      "Attestaties die bij onboarding automatisch worden uitgegeven",
    attestationsHint:
      "Geldt voor elk nieuw lid van deze organisatie, niet alleen voor deze uitnodiging.",
    attestationsEmpty: "Er worden nog geen attestaties automatisch uitgegeven.",
    attestationsNoTemplates:
      "Maak een attestatiesjabloon voor een natuurlijk persoon om er een uit te geven.",
    addMore: "Meer toevoegen",
    removeAttestation: "{{name}} verwijderen",
    preview: {
      open: "E-mail voorbeeld",
      title: "Welkom bij {{org}} op Yivi",
      greeting: "Hallo,",
      body: "Je bent uitgenodigd voor {{org}}. Open onderstaande link op je telefoon met Yivi geïnstalleerd om je wallet te koppelen.",
      expiry: "Deze uitnodiging verloopt over 7 dagen.",
    },
    appNote:
      "Het lid heeft de persoonlijke Yivi-app nodig om te accepteren. Hun BSN en andere persoonsgegevens blijven op hun telefoon.",
  },
  memberDetail: {
    title: "Lid",
    notFound: "Dit lid kon niet worden gevonden.",
    issue: "Attestatie uitgeven",
    attestations: "Uitgegeven attestaties",
    attestationsPlaceholder:
      "Attestaties uitgeven komt binnenkort beschikbaar.",
    timeline: {
      title: "Activiteitstijdlijn",
      empty: "Er is nog geen activiteit voor dit lid vastgelegd.",
      error: "De activiteit van dit lid laden mislukt: {{message}}",
      by: "door {{actor}}",
      loadMore: "Meer laden",
    },
    active: "Actief lid",
    identifiedOn: "Geïdentificeerd op",
    never: "Nooit",
    identityDueOn: "Heridentificeren vóór",
    memberType: "Type lid",
    externalOrganisation: "Werkt voor",
    requestIdentification: "Identificatie aanvragen",
    requestIdentificationHint:
      "Vraagt dit lid om nu zijn identiteit opnieuw te bevestigen. Het lid krijgt een e-mail met een link.",
    identityRequested: "Identificatie aangevraagd",
    vogValidUntil: "VOG geldig tot",
    vogNone: "Geen VOG bekend",
    requestVog: "VOG aanvragen",
    requestVogHint:
      "Vraagt dit lid om nu een VOG in te dienen. Het lid krijgt een e-mail met een link om hem in te dienen, zonder in te loggen.",
    vogRequested: "VOG aangevraagd",
    uploadVog: "VOG uploaden namens lid",
    uploadVogHint:
      "Uploadt en valideert een VOG-PDF op dezelfde manier als de eigen upload van het lid; vergeleken met de vastgelegde identiteit.",
    uploadVogError: "Kon deze VOG niet controleren: {{message}}",
    vogHistory: {
      title: "VOG-geschiedenis",
      empty: "Er is nog geen VOG gecontroleerd voor dit lid.",
      error: "VOG-geschiedenis laden mislukt: {{message}}",
      columns: {
        checkedAt: "Gecontroleerd",
        method: "Methode",
        result: "Resultaat",
        validUntil: "Geldig tot",
      },
      methodPdf: "PDF-upload",
      methodCredential: "pbdf.vog-credential",
      resultMismatch: "Identiteit komt niet overeen",
      resultInsufficientScope: "Vereiste codes ontbreken",
    },
    sendMessage: "Bericht versturen",
    offboard: "Lid off-boarden",
    offboardConfirm: {
      title: "Lid off-boarden",
      body: "{{name}} verwijderen uit deze organisatie? Ze verliezen direct toegang. Hun account wordt hiermee niet verwijderd.",
      lastAdmin:
        "Dit is de enige beheerder van de organisatie. Maak eerst een ander lid beheerder.",
      error: "Lid off-boarden mislukt: {{message}}",
      confirm: "Off-boarden",
    },
  },
  memberEdit: {
    title: "Lid bewerken",
    jobTitlePlaceholder: "bijv. Engineering Lead",
    noDepartment: "Geen afdeling",
    memberType: "Type lid",
    memberTypeEmployee: "Medewerker",
    memberTypeExternal: "Extern",
    memberTypeHint:
      "Voor externen kun je een kortere heridentificatietermijn instellen dan voor medewerkers.",
    externalOrganisation: "Werkt voor",
    externalOrganisationPlaceholder: "bijv. Contractors BV",
    canReviewHint:
      "Beslist over identiteitscontroles en gegevensverzoeken bij Beoordelingen. Beheerders mogen dit altijd.",
    lastAdmin:
      "Dit is de enige beheerder van de organisatie. Maak eerst een ander lid beheerder.",
  },
  signing: {
    title: "Documenten ondertekenen",
    subtitle:
      "Elektronische handtekeningen via de ondertekenprovider van je organisatie",
    credentialTitle: "Ondertekencertificaat",
    credentialDescription:
      "Je ondertekencertificaat wordt eenmalig opgehaald en voor elke handtekening hergebruikt. Om het te koppelen identificeer je je met je wallet-app.",
    credentialIdLabel: "Certificaat-ID",
    keyAlgoLabel: "Sleutelalgoritme",
    notLinked: "Er is nog geen ondertekencertificaat gekoppeld.",
    linkButton: "Ondertekencertificaat koppelen",
    relinkButton: "Certificaat opnieuw koppelen",
    linkedToast: "Ondertekencertificaat gekoppeld.",
    linkFailedToast:
      "Het koppelen van het ondertekencertificaat is niet voltooid.",
    linkMismatchToast:
      "De naam die je hebt gedeeld is niet de naam van je account. Het ondertekencertificaat is daarom niet gekoppeld. Gebruik hetzelfde document waarmee je je hebt geïdentificeerd.",
    credentialLoadError: "Kon je ondertekencertificaat niet laden.",
    walletHint:
      "Je wordt doorgestuurd naar de ondertekenprovider om je te identificeren met je wallet-app en daarna teruggebracht.",
    signTitle: "Een document ondertekenen",
    signDescription:
      "Upload een PDF. De hash wordt met je wallet geautoriseerd, door de provider ondertekend en de ondertekende PDF wordt aan je teruggegeven.",
    signNeedsCredential: "Koppel eerst een ondertekencertificaat.",
    signButton: "Document ondertekenen",
    reviewButton: "Bekijken en ondertekenen",
    viewer: {
      label: "Document {{filename}}",
      loading: "Het document wordt geladen…",
      error:
        "Het document kan niet worden getoond. Laad de pagina opnieuw voordat je ondertekent.",
      page: "Pagina {{page}} van {{total}}",
      previous: "Vorige pagina",
      next: "Volgende pagina",
    },
    requestTitle: "Ondertekenverzoek",
    requestPending: "Wachten tot je de handtekening in je wallet autoriseert…",
    requestCompleted: "{{filename}} is ondertekend.",
    requestFailed: "Ondertekenen mislukt: {{reason}}",
    requestFailedGeneric: "het verzoek is niet voltooid",
    requestDeclined: "{{name}} heeft geweigerd dit document te ondertekenen.",
    requestDeclinedReason: "Reden: {{reason}}",
    requestLoadError: "Kon het ondertekenverzoek niet laden.",
    downloadButton: "Ondertekende PDF downloaden",
    downloadedToast: "Ondertekend document gedownload.",
    downloadError: "Kon het ondertekende document niet downloaden.",
    notConfigured:
      "Configureer eerst een CSC-ondertekenprovider in de instellingen.",
    mailNotConfigured:
      "Stel eerst e-mailbezorging in en zet die aan in de instellingen: ondertekenaars worden per e-mail gevraagd te tekenen.",
    mailRequiredTitle: "Stel eerst e-mailbezorging in",
    mailRequiredAdmin:
      "Ondertekenaars worden per e-mail gevraagd te tekenen, en deze organisatie heeft nog geen e-mailbezorging (SMTP) ingesteld en aangezet. Een verzoek dat je nu aanmaakt zou niemand bereiken.",
    mailRequiredMember:
      "Ondertekenaars worden per e-mail gevraagd te tekenen, en deze organisatie heeft nog geen e-mailbezorging ingesteld. Vraag een beheerder om dit in de instellingen in te stellen.",
    mailRequiredAction: "Open de e-mailinstellingen",
    noCredentialError:
      "Koppel een ondertekencertificaat voordat je ondertekent.",
    credentialMismatchError:
      "De naam op je ondertekencertificaat is niet de naam van je account. Koppel het opnieuw, met hetzelfde document waarmee je je hebt geïdentificeerd.",
    startError: "Kon het ondertekenen niet starten: {{message}}",
    tabToSign: "Te ondertekenen",
    tabNew: "Nieuw verzoek",
    tabCredential: "Mijn certificaat",
    tabHistory: "Geschiedenis",
    newTitle: "Nieuw ondertekenverzoek",
    newDescription:
      "Upload een PDF, kies wie moet ondertekenen en waar het ondertekende document naartoe moet.",
    documentLabel: "Document (PDF)",
    documentChoose: "Bestand kiezen",
    documentReplace: "Bestand vervangen",
    documentRemove: "Verwijderen",
    documentNone: "Geen bestand gekozen",
    documentTooLarge: "Het document is groter dan {{size}}.",
    signersLabel: "Ondertekenaars",
    signersHint:
      "Voeg iedereen toe die moet ondertekenen, in de volgorde waarin ze tekenen. Een lid tekent vanuit zijn eigen account; een externe ondertekenaar krijgt een link per e-mail en tekent met zijn eigen wallet.",
    signersEmpty: "Nog geen ondertekenaars toegevoegd.",
    addSignerLabel: "Ondertekenaar toevoegen",
    addSigner: "Toevoegen",
    removeSigner: "{{name}} verwijderen",
    externalTag: "extern",
    externalHint:
      "De ondertekenaar krijgt een eenmalige link per e-mail. Een account is niet nodig.",
    externalNamePlaceholder: "Naam (optioneel)",
    externalEmailPlaceholder: "ondertekenaar@voorbeeld.nl",
    searchMembers: "Zoek leden…",
    noMembers: "Geen leden gevonden.",
    orderLabel: "Volgorde van ondertekenen",
    parallelHint: "Ondertekenaars mogen in willekeurige volgorde ondertekenen.",
    sequentialHint:
      "Ondertekenaars ondertekenen na elkaar, in de gekozen volgorde.",
    recipientLabel: "Bezorgen aan",
    recipientEmailPlaceholder: "ontvanger@voorbeeld.nl",
    recipientQerdsPlaceholder: "QERDS-adres",
    recipientNamePlaceholder: "Naam ontvanger (optioneel)",
    messagePlaceholder: "Bericht aan de ontvanger (optioneel)",
    messageSignersPlaceholder: "Bericht aan de ondertekenaars (optioneel)",
    createdToast: "Ondertekenverzoek aangemaakt.",
    documentStepHint: "Upload de PDF die iedereen gaat ondertekenen.",
    documentMeta_one: "{{count}} ondertekenaar",
    documentMeta_other: "{{count}} ondertekenaars",
    wizardBack: "Terug",
    wizardNext: "Doorgaan",
    sendRequest: "Verzoek versturen",
    steps: {
      document: "Document",
      signees: "Ondertekenaars",
      placement: "Plaatsing",
      delivery: "Bezorging",
    },
    deliveryTitle: "Waar moet het ondertekende document naartoe?",
    deliveryStepHint:
      "Dit gebeurt zodra iedereen heeft ondertekend. Je kunt het altijd downloaden bij Geschiedenis.",
    deliveryNoneDesc: "Er wordt niets verstuurd. Op te halen bij Geschiedenis.",
    deliverySignersDesc:
      "Iedereen die heeft ondertekend krijgt de pdf per e-mail.",
    deliveryEmailDesc: "Gewone bijlage aan de ontvanger.",
    deliveryQerdsDesc: "Aangetekende bezorging aan de genoemde ontvanger.",
    summaryTitle: "Klaar om te versturen",
    summaryMarksLabel: "Merktekens geplaatst",
    summaryOrderLabel: "Volgorde",
    summaryDeliveryLabel: "Bezorging",
    noVisibleMarkWarning: "{{name}} ondertekent zonder zichtbaar merkteken.",
    placement: {
      railTitle: "Waar tekent elke ondertekenaar?",
      railHint:
        "Kies een ondertekenaar, kies handtekening, paraaf of datum en klik op de pagina. Een ondertekenaar zonder merkteken tekent nog steeds, alleen zonder zichtbaar veld.",
      applyInitials: "Paraaf toepassen op",
      thisPageOnly: "Alleen deze pagina",
      everyPageCount: "Elke pagina ({{count}})",
      noMark: "Geen merkteken",
      onThisPage_one: "{{count}} merkteken op deze pagina",
      onThisPage_other: "{{count}} merktekens op deze pagina",
      clickToPlace:
        "Klik op de pagina om een merkteken voor {{name}} te plaatsen. Sleep om te verplaatsen, of selecteer en gebruik de pijltjestoetsen.",
      signerLegend: "Plaatsen voor",
      markCount_one: "{{count}} merkteken",
      markCount_other: "{{count}} merktekens",
      kindSignature: "Handtekeningveld",
      kindParaph: "Paraaf",
      kindDate: "Datum",
      dateMark: "Datum · {{name}}",
      dateHint:
        "De datum waarop deze ondertekenaar tekent wordt hier bij het ondertekenen ingevuld, bijvoorbeeld 2026-08-11.",
      dateWithTime: "Ook het tijdstip (2026-08-11 14:32 CET)",
      removeDate: "Datum verwijderen",
      firstPage: "Eerste pagina",
      previousPage: "Vorige pagina",
      nextPage: "Volgende pagina",
      lastPage: "Laatste pagina",
      pageOf: "Pagina {{page}} van {{count}}",
      placeOnPage: "Midden op deze pagina plaatsen",
      widthLabel: "Breedte (pt)",
      heightLabel: "Hoogte (pt)",
      removeMark: "Van deze pagina verwijderen",
      removeParaphs: "Alle parafen verwijderen",
      markLabel:
        "{{kind}} voor {{name}} op pagina {{page}}, op {{x}} bij {{y}} punten. Gebruik de pijltjestoetsen om het te verplaatsen.",
      keyboardHint:
        "Sleep een merkteken om het te verplaatsen, of selecteer het en gebruik de pijltjestoetsen. Houd Shift ingedrukt voor grotere stappen.",
      loadError: "Kon deze PDF niet openen om te plaatsen.",
      incomplete:
        "Geef elke ondertekenaar een handtekeningveld, of verwijder alle plaatsingen om zonder zichtbare merktekens te ondertekenen.",
    },
    toSignEmpty: "Er wachten geen documenten op jouw handtekening.",
    toSignError:
      "Kon de documenten die op jouw handtekening wachten niet laden.",
    requestedBy: "Aangevraagd door {{name}}",
    requestedViaApi: "Aangevraagd via de API",
    alreadySigned: "Je hebt dit document al ondertekend.",
    notYourTurn: "Een eerdere ondertekenaar moet eerst tekenen.",
    signInProgress:
      "Er wordt al een handtekening gezet; probeer het zo opnieuw.",
    modeLabel: {
      parallel: "Willekeurige volgorde",
      sequential: "Op volgorde",
    },
    channel: {
      none: "Niet versturen (alleen downloaden)",
      signers: "E-mail naar de ondertekenaars",
      email: "E-mail naar iemand anders",
      qerds: "QERDS (aangetekende bezorging)",
    },
    signerStatus: {
      pending: "In afwachting",
      signed: "Ondertekend",
      failed: "Mislukt",
      declined: "Geweigerd",
    },
    signerKind: {
      internal: "Lid van de organisatie",
      external: "Externe ondertekenaar",
    },
    requestStatus: {
      awaitingSignatures: "Wacht op handtekeningen",
      completed: "Voltooid",
      failed: "Mislukt",
      declined: "Geweigerd",
    },
    decline: {
      button: "Weigeren",
      dialogTitle: "Weigeren te ondertekenen",
      dialogHint:
        "De aanvrager krijgt te horen dat je hebt geweigerd. Dit kan niet ongedaan worden gemaakt.",
      reasonLabel: "Reden (optioneel)",
      reasonPlaceholder: "Laat de aanvrager weten waarom (optioneel)",
      confirm: "Document weigeren",
      toastSuccess: "Je hebt geweigerd dit document te ondertekenen.",
      toastError: "Kon niet weigeren. Probeer het opnieuw.",
    },
    deliveryStatus: {
      notRequested: "Geen bezorging",
      pending: "Bezorgen…",
      delivered: "Bezorgd",
      failed: "Bezorging mislukt",
    },
    external: {
      askedBy: "{{org}} vraagt je dit document te ondertekenen",
      youLabel: "Je ondertekent als",
      progressLabel: "Handtekeningen",
      progress: "{{signed}} van {{total}}",
      reviewDocument: "Openen in een nieuw tabblad",
      needsCredential:
        "Koppel eerst je ondertekencertificaat. Daarvoor identificeer je je één keer met je wallet-app; daarna kun je ondertekenen.",
      linkButton: "Ondertekencertificaat koppelen",
      signButton: "Document ondertekenen",
      declineButton: "Weigeren",
      notYourTurn:
        "Een eerdere ondertekenaar moet eerst tekenen. Kom later terug via deze link.",
      linkedToast: "Ondertekencertificaat gekoppeld.",
      linkFailedToast:
        "Het koppelen van het ondertekencertificaat is niet voltooid.",
      startError: "Kon niet starten. Probeer het opnieuw.",
      declineError: "Kon niet weigeren. Probeer het opnieuw.",
      attemptFailed:
        "Je laatste poging is niet voltooid. Je kunt het opnieuw proberen.",
      signedTitle: "Je hebt dit document ondertekend",
      signedAllHint: "Iedereen heeft ondertekend. Het document is compleet.",
      signedWaitingHint: "De andere ondertekenaars moeten nog tekenen.",
      declinedTitle: "Je hebt geweigerd te ondertekenen",
      declinedHint: "De aanvrager is op de hoogte gebracht.",
      requestDeclinedTitle: "Dit verzoek is geweigerd",
      requestDeclinedHint:
        "Een andere ondertekenaar heeft geweigerd dit document te ondertekenen.",
      failedTitle: "Dit verzoek is niet voltooid",
      failedHint:
        "Neem contact op met de organisatie die je om een handtekening vroeg.",
      invalidTitle: "Deze link is niet meer geldig",
      invalidHint:
        "De link is verlopen of al gebruikt. Vraag de organisatie om een nieuwe.",
      errorTitle: "Er ging iets mis",
      errorHint:
        "Kon dit ondertekenverzoek niet laden. Probeer het later opnieuw.",
      walletHint:
        "Je wordt doorgestuurd naar de ondertekenprovider om je te identificeren met je wallet-app en daarna teruggebracht.",
      returnTo: "Terug naar {{host}}",
    },
    authorize: {
      link: {
        title: "Identificeer je om je ondertekencertificaat te krijgen",
        choose:
          "In de Yivi-app kies je wat je deelt: je paspoort, identiteitskaart of verblijfsvergunning, of je geregistreerde persoonsgegevens (BRP).",
        document:
          "In de Yivi-app deel je je paspoort, identiteitskaart of verblijfsvergunning.",
        name: "De naam die je deelt is de naam bij je handtekening.",
      },
      sign: {
        title: "Keur het ondertekenen van {{document}} goed",
        titleUnnamed: "Keur het ondertekenen van dit document goed",
        intro: "Keur deze handtekening goed in de Yivi-app.",
        sourceMrtd:
          "Deel je paspoort, identiteitskaart of verblijfsvergunning. Het moet hetzelfde document zijn als waarmee je ondertekencertificaat is uitgegeven.",
        sourceBrp:
          "Deel je geregistreerde persoonsgegevens (BRP). Het moeten dezelfde gegevens zijn als waarmee je ondertekencertificaat is uitgegeven.",
      },
      scanHint:
        "Scan de QR-code met de Yivi-app, of open de app op dit apparaat.",
      openYivi: "Open de Yivi-app",
      cancelError: "Kon niet annuleren. Probeer het opnieuw.",
      leaving: "Je wordt teruggebracht…",
      finishing: "Goedgekeurd. Bezig met afronden…",
      dialogTitle: "Keur goed in de Yivi-app",
      denied: {
        title: "Niet goedgekeurd",
        identityMismatch:
          "De identiteit die je deelde is niet die waarvoor je ondertekencertificaat is uitgegeven.",
        identityIncomplete:
          "Wat je deelde bevatte geen naam of geboortedatum en kan dus niet worden gebruikt om te ondertekenen.",
        generic: "Dit is niet goedgekeurd.",
        continue: "Doorgaan",
      },
      expired: {
        title: "Deze autorisatie is verlopen",
        message: "Begin opnieuw vanaf de ondertekenpagina.",
      },
      error: {
        title: "Er ging iets mis",
        message: "Kon deze autorisatie niet laden. Probeer het later opnieuw.",
      },
    },
  },
  signedDocuments: {
    title: "Ondertekende documenten",
    subtitle: "Geschiedenis van ondertekenverzoeken en hun bezorging",
    adminOnly:
      "Alleen beheerders kunnen de geschiedenis van ondertekende documenten bekijken.",
    loadError: "Kon de ondertekende documenten niet laden: {{message}}",
    empty: "Nog geen ondertekenverzoeken.",
    emptyOwn: "Je hebt nog geen ondertekenverzoeken aangemaakt of ondertekend.",
    loadMore: "Meer laden",
    download: "Downloaden",
    columns: {
      created: "Aangemaakt",
      document: "Document",
      signers: "Ondertekenaars",
      recipient: "Ontvanger",
      status: "Status",
      actions: "Acties",
    },
    remind: {
      button: "Herinnering sturen",
      last: "Laatst herinnerd {{when}}",
      sent_one: "Herinnering verstuurd naar {{count}} ondertekenaar.",
      sent_other: "Herinnering verstuurd naar {{count}} ondertekenaars.",
      partial_one:
        "De herinnering is verstuurd, maar {{count}} ondertekenaar kon niet worden bereikt.",
      partial_other:
        "De herinnering is verstuurd, maar {{count}} ondertekenaars konden niet worden bereikt.",
      tooSoon:
        "De ondertekenaars zijn zojuist al herinnerd. Probeer het later opnieuw.",
      nobody: "Er wordt voor dit verzoek op niemand meer gewacht.",
      error: "De herinnering kon niet worden verstuurd.",
    },
  },
  settings: {
    title: "Instellingen",
    subtitle: "Profiel en voorkeuren van de organisatie",
    tabOrg: "Organisatie",
    tabMandates: "Mandaten",
    tabIdentity: "Identiteit",
    tabScreening: "Screening (VOG)",
    tabBranding: "Huisstijl",
    tabPrivacy: "Gegevens en privacy",
    dataExport: {
      title: "Alle gegevens downloaden",
      intro:
        "Eén ZIP-bestand met alles wat deze organisatie in de wallet heeft: de organisatie en haar leden, attestaties, berichten met hun bewijs, ondertekende documenten, identiteitscontroles waarvan de gegevens nog bewaard worden, instellingen en het auditlog. Wachtwoorden, sleutels en gegevens die al verwijderd zijn, zitten er niet in.",
      audit:
        "De download komt in het auditlog. Andere beheerders kunnen er een e-mail over krijgen onder Communicatie › Notificaties.",
      button: "ZIP downloaden",
      error: "Het downloaden is mislukt. Probeer het opnieuw.",
    },
    tabCommunication: "Communicatie",
    tabEmail: "E-mail",
    tabMailTemplates: "E-mailteksten",
    tabSlack: "Slack",
    tabTeams: "Microsoft Teams",
    tabNotifications: "Notificaties",
    tabIssuer: "Uitgever",
    tabProvisioning: "Directorysynchronisatie",
    tabSigning: "Ondertekenen",
    tabPostguard: "PostGuard",
    tabWallets: "Wallets",
    brandingWallet: "Uitstraling",
    brandingWalletHint:
      "Eén uitstraling voor de business wallet, de verificatiemail, de gehoste pagina en de Idem-app.",
    brandingExternal: "Naam en contact",
    brandingExternalHint:
      "Wat de verificatiemail, de gehoste pagina en de Idem-app zeggen tegen een persoon buiten de organisatie.",
    unsaved: {
      title: "Weggaan zonder op te slaan?",
      message: "Je wijzigingen in de huisstijl zijn niet opgeslagen.",
      leave: "Weggaan",
    },
    adminOnly: "Alleen organisatiebeheerders kunnen instellingen beheren.",
    discard: "Verwerpen",
    organisation: {
      title: "Organisatie",
      editName: "Naam wijzigen",
      name: "Naam",
      shortName: "Korte naam",
      wallet: {
        title: "Business wallet",
        hint: "Uit je registratie; neem contact op met support om dit te wijzigen.",
        kvkNumber: "KVK-nummer",
        euid: "EUID",
        address: "Digitaal adres",
        noAddress: "Geen standaard digitaal adres",
        status: "Status",
      },
      statuses: {
        active: "Actief",
        suspended: "Geschorst",
        revoked: "Ingetrokken",
      },
      internalId: "Intern ID, voor support:",
    },
  },
  notifications: {
    heading: "Gebeurtenisnotificaties",
    description:
      "Kies over welke gebeurtenissen je organisatie een notificatie krijgt, en via welk kanaal. Alleen beheerders worden genotificeerd; bezorging gebruikt de e-mail- en Slack-instellingen van de organisatie.",
    eventColumn: "Gebeurtenis",
    groups: {
      membership: "Leden",
      wallet: "Wallet",
      qerds: "Beveiligd berichtenverkeer",
      postguard: "PostGuard",
      attestation: "Attestaties",
      signing: "Documenten ondertekenen",
    },
    channels: {
      email: "E-mail",
      slack: "Slack",
      msteams: "Microsoft Teams",
    },
    slackNotConfigured:
      "Slack is nog niet geconfigureerd, dus Slack-notificaties worden pas bezorgd zodra je dit instelt.",
    configureSlack: "Slack configureren",
    teamsNotConfigured:
      "Microsoft Teams is nog niet geconfigureerd, dus Teams-notificaties worden pas bezorgd zodra je dit instelt.",
    configureTeams: "Microsoft Teams configureren",
    loadError: "Kon notificatie-instellingen niet laden: {{message}}",
    saveError: "Kon notificatie-instellingen niet opslaan: {{message}}",
  },
  identitySettings: {
    heading: "Heridentificatie",
    description:
      "Leden bewijzen hun identiteit met een paspoort, ID-kaart of verblijfsvergunning als ze lid worden. Stel in hoe vaak ze dat opnieuw moeten doen, en wat er gebeurt als dat niet gebeurt.",
    intervals: "Hoe vaak",
    employeeInterval: "Medewerkers",
    externalInterval: "Externen",
    intervalHint:
      "Gerekend vanaf het moment dat het lid zijn identiteit voor het laatst bewees. Externen worden meestal vaker opnieuw gecontroleerd dan medewerkers.",
    intervalOff: "Nooit",
    intervalMonths_one: "Elke maand",
    intervalMonths_other: "Elke {{count}} maanden",
    reminders: "Herinneringen",
    reminderDaysBefore: "Herinneren vóór de termijn",
    reminderDaysBeforePlaceholder: "bijv. 30, 14, 7",
    reminderDaysBeforeHint:
      "Aantal dagen vóór de termijn, gescheiden door komma's. De hoogste waarde bepaalt ook wanneer een lid als binnenkort verlopen wordt weergegeven.",
    overdueReminderIntervalDays: "Herhalen elke",
    overdueReminderIntervalDaysHint:
      "Het aantal dagen tussen herinneringen zodra een lid over de termijn is.",
    overdueReminderMaxCount: "Maximaal",
    overdueReminderMaxCountHint:
      "Het totale aantal herinneringen dat één termijn oplevert, zodat niemand eindeloos wordt gemaild.",
    days_one: "{{count}} dag",
    days_other: "{{count}} dagen",
    reminders_one: "{{count}} herinnering",
    reminders_other: "{{count}} herinneringen",
    credential: "Versheid van de credential",
    credentialMaxAgeDays: "Accepteer een credential van maximaal",
    credentialMaxAgeOff: "Elke leeftijd",
    credentialMaxAgeHint:
      "Weigert een heridentificatie waarvan de paspoort-, ID-kaart- of verblijfsvergunningcredential langer geleden bij de uitgever is opgehaald dan dit. Het lid moet dan eerst een nieuwe in de wallet ophalen. Staat standaard uit.",
    consequence: "Als een lid over de termijn is",
    consequenceFlag: "Alleen markeren",
    consequenceFlagHint:
      "Toont de status in de ledenlijst en op de detailpagina, stuurt de herinneringen, en verandert verder niets.",
    consequenceBlock: "Markeren en blokkeren",
    consequenceBlockHint:
      "Weigert daarnaast credentials uit te geven aan het lid en weigert het lid als ondertekenaar tot het zich opnieuw identificeert. Leesrechten en bestaande sessies blijven ongemoeid.",
    save: "Instellingen opslaan",
    saveError:
      "Instellingen voor heridentificatie opslaan mislukt: {{message}}",
    loadError: "Instellingen voor heridentificatie laden mislukt: {{message}}",
    reminderDaysInvalid:
      "Voer herinneringsdagen in als hele getallen boven nul, gescheiden door komma's.",
    unconfigured:
      "Heridentificatie staat uit voor deze organisatie: er worden geen termijnen berekend en geen herinneringen verstuurd tot je een interval opslaat.",
    recomputeNote:
      "Bij opslaan wordt de termijn van elk lid opnieuw berekend vanaf het moment dat het zijn identiteit voor het laatst bewees.",
  },
  screeningSettings: {
    heading: "Ledenscreening (VOG)",
    description:
      "Leden bewijzen dat zij een geldige Verklaring Omtrent het Gedrag (VOG) hebben door deze te uploaden, live gecontroleerd bij validatie.nl, of door de pbdf.vog-credential te delen zodra je dat toestaat. De organisatie bewaart alleen de uitkomst, nooit het document.",
    requiredFor: "Vereist voor",
    requiredForNobody: "Niemand",
    requiredForEmployees: "Medewerkers",
    requiredForExternals: "Externen",
    requiredForBoth: "Medewerkers en externen",
    requiredCodes: "Vereiste functieaspecten",
    requiredCodesHint:
      "De VOG van een lid moet elke hier geselecteerde code dekken. Codes zijn Justis' eigen nummering; een waarde die je sector vereist maar die hier niet staat, kun je hieronder toevoegen.",
    aspectCode: "Aspect {{code}}",
    extraCodes: "Overige vereiste codes",
    extraCodesPlaceholder: "bijv. 43, 91",
    extraCodesHint:
      "Tweecijferige specifieke-screeningsprofielnummers, gescheiden door komma's, naast de functieaspecten hierboven.",
    extraCodesInvalid: "Voer tweecijferige codes in, gescheiden door komma's.",
    maxAge: "Maximale leeftijd bij upload",
    maxAgeOff: "Elke leeftijd",
    maxAgeHint:
      "Weigert een VOG waarvan de afgiftedatum ouder is dan dit. Staat standaard uit.",
    recheck: "Hercontrole-interval",
    employeeInterval: "Medewerkers",
    externalInterval: "Externen",
    intervalOff: "Nooit",
    intervalMonths_one: "Elke maand",
    intervalMonths_other: "Elke {{count}} maanden",
    recheckAnchor: "Reken het interval vanaf",
    recheckAnchorIssueDate: "De afgiftedatum van de VOG",
    recheckAnchorCheckedAt: "De controledatum",
    reminders: "Herinneringen",
    reminderDaysBefore: "Herinneren vóór verlopen",
    reminderDaysBeforePlaceholder: "bijv. 30, 14, 7",
    reminderDaysBeforeHint:
      "Aantal dagen vóór verlopen, gescheiden door komma's. De hoogste waarde bepaalt ook wanneer een lid als binnenkort verlopen wordt weergegeven.",
    overdueReminderIntervalDays: "Herhalen elke",
    overdueReminderIntervalDaysHint:
      "Het aantal dagen tussen herinneringen zodra de VOG van een lid is verlopen.",
    overdueReminderMaxCount: "Maximaal",
    overdueReminderMaxCountHint:
      "Het totale aantal herinneringen dat één verlooptermijn oplevert, zodat niemand eindeloos wordt gemaild.",
    days_one: "{{count}} dag",
    days_other: "{{count}} dagen",
    reminders_one: "{{count}} herinnering",
    reminders_other: "{{count}} herinneringen",
    consequence: "Als de VOG van een lid over de termijn is",
    consequenceFlag: "Alleen markeren",
    consequenceFlagHint:
      "Toont de status in de ledenlijst en op de detailpagina, en stuurt de herinneringen.",
    consequenceBlock: "Markeren en blokkeren",
    consequenceBlockHint:
      "Gereserveerd voor een volgende release; gedraagt zich vandaag als alleen markeren.",
    credential: "pbdf.vog-credential",
    acceptCredential: "De pbdf.vog-credential accepteren",
    acceptCredentialHint:
      "Deze credential wordt uitgegeven door Stichting Privacy by Design over een VOG die zij op het moment van uitgifte hebben gevalideerd - het is geen actuele verklaring van Justis, en Justis kan deze niet intrekken. Accepteer deze afweging alleen als dat past bij uw toepassing; de altijd actieve PDF-upload valideert rechtstreeks bij Justis.",
    save: "Instellingen opslaan",
    saveError: "Screeninginstellingen opslaan mislukt: {{message}}",
    loadError: "Screeninginstellingen laden mislukt: {{message}}",
    unconfigured:
      "Screening staat uit voor deze organisatie: er wordt geen lid om een VOG gevraagd tot je een beleid opslaat.",
    recomputeNote:
      "Bij opslaan wordt de VOG-vervaldatum van elk lid herberekend onder het nieuwe hercontrole-interval.",
  },
  provisioningSettings: {
    heading: "Microsoft Entra ID",
    description:
      "Synchroniseer uw leden en afdelingen vanuit uw Microsoft Entra-directory. Ingerichte personen worden uitgenodigd: zij tonen hun identiteit aan met hun wallet voordat hun lidmaatschap actief is.",
    source: "Bron",
    tenantId: "Directory- (tenant-)ID",
    tenantIdPlaceholder: "bijv. 00000000-0000-0000-0000-000000000000",
    clientId: "Toepassings- (client-)ID",
    clientIdPlaceholder: "bijv. 11111111-1111-1111-1111-111111111111",
    clientSecret: "Clientgeheim",
    secretPlaceholder: "Waarde van het clientgeheim",
    secretUnchanged: "Laat leeg om het opgeslagen geheim te behouden",
    groupId: "Groeps-ID",
    groupIdPlaceholder: "bijv. 22222222-2222-2222-2222-222222222222",
    groupIdHint:
      "Alleen leden van deze groep worden gesynchroniseerd. Laat leeg om de hele directory te synchroniseren.",
    adminGroupIds: "Beheerdersgroep-ID's",
    adminGroupIdsPlaceholder: "Eén groeps-ID per regel",
    adminGroupIdsHint:
      "Leden van deze groepen worden organisatiebeheerder. Eén groeps-ID per regel.",
    enabled: "Directorysynchronisatie inschakelen",
    enabledHint:
      "Indien ingeschakeld wordt de directory automatisch volgens een schema gesynchroniseerd.",
    credentialsRequired:
      "Vul de tenant-ID en de toepassings- (client-)ID in voordat u synchronisatie inschakelt.",
    secretRequired:
      "Vul een clientgeheim in voordat u synchronisatie inschakelt.",
    saveError:
      "Kon de instellingen voor directorysynchronisatie niet opslaan: {{message}}",
    saveErrors: {
      no_encryption_key:
        "Deze omgeving kan geen clientgeheim opslaan omdat er geen encryptiesleutel voor directory is ingesteld. Vraag de serverbeheerder om PROVISIONING_ENCRYPTION_KEY in te stellen.",
    },
    loadError:
      "Kon de instellingen voor directorysynchronisatie niet laden: {{message}}",
    syncHeading: "Nu synchroniseren",
    syncDescription:
      "Voer direct een synchronisatie uit met de opgeslagen configuratie. Dit kan enkele minuten duren bij een grote directory.",
    syncNow: "Nu synchroniseren",
    syncDisabled:
      "Sla eerst een ingeschakelde configuratie op voordat u synchroniseert.",
    lastRun: "Laatste run:",
    lastRunError: "Laatste fout: {{message}}",
    runStatus: {
      succeeded: "Geslaagd",
      failed: "Mislukt",
    },
    resultSummary:
      "{{invited}} uitgenodigd, {{updated}} bijgewerkt, {{removed}} verwijderd, {{departments}} afdelingen aangemaakt.",
    skipCount_one: "{{count}} overgeslagen ({{reason}})",
    skipCount_other: "{{count}} overgeslagen ({{reason}})",
    skipReasons: {
      incomplete: "naam of e-mail ontbreekt",
      conflict: "e-mail al in gebruik",
      last_admin: "zou de laatste beheerder verwijderen",
      removed_locally: "hier verwijderd",
    },
    syncError: "De synchronisatie is mislukt: {{message}}",
    syncErrors: {
      not_configured:
        "Directorysynchronisatie is niet geconfigureerd voor deze organisatie.",
      disabled:
        "Directorysynchronisatie is uitgeschakeld. Schakel het in en sla eerst op.",
      unknown_source: "Deze omgeving heeft geen driver voor de gekozen bron.",
      incomplete_config:
        "De configuratie is onvolledig. Controleer de tenant-ID, client-ID en het geheim.",
      empty_directory:
        "De bron gaf geen accounts terug, dus er is niets gewijzigd. Controleer het geheim, de groeps-ID en de rechten.",
      sync_timeout:
        "De synchronisatie is niet op tijd voltooid. Probeer opnieuw.",
      sync_failed:
        "Kon de directory niet bereiken. Controleer het geheim en de rechten en bekijk de laatste fout hierboven.",
    },
    setup: {
      heading: "De Entra-app-registratie instellen",
      intro:
        "Maak een app-registratie in Microsoft Entra ID, geef deze leesrechten op uw directory en plak de gegevens hierboven.",
      steps: [
        "Registreer in het Microsoft Entra-beheercentrum een nieuwe toepassing (één tenant).",
        "Voeg onder API-machtigingen de Microsoft Graph-toepassingsmachtigingen User.Read.All en GroupMember.Read.All toe.",
        "Verleen beheerderstoestemming voor die machtigingen.",
        "Maak onder Certificaten en geheimen een clientgeheim aan en kopieer de waarde.",
        "Kopieer de directory- (tenant-)ID en toepassings- (client-)ID van het overzicht van de app en plak alle drie hierboven.",
      ],
    },
  },
  issuerSettings: {
    title: "Uitgever-instantie",
    intro:
      "Deze organisatie geeft attestaties uit vanuit haar eigen Veramo-uitgeversinstantie. De instantienaam is het padsegment waar offers naartoe worden gerouteerd; de weergavenaam en het logo vormen de branding van de uitgever die in wallets wordt getoond.",
    instanceName: "Instantienaam",
    displayName: "Weergavenaam",
    logo: "Logo",
    logoChoose: "Bestand kiezen",
    logoRemove: "Verwijderen",
    logoHint: "PNG, JPEG, GIF, WebP of SVG, maximaal 512 KB.",
    logoTypeInvalid:
      "Het logo moet een PNG-, JPEG-, GIF-, WebP- of SVG-afbeelding zijn.",
    logoTooLarge: "Het logo mag maximaal 512 KB groot zijn.",
    logoPreviewAlt: "Logovoorbeeld",
    enabled: "Ingeschakeld",
    enabledHint:
      "Routeer de offers van deze organisatie naar haar eigen instantie",
    instanceNameInvalid:
      "De instantienaam moet een slug met kleine letters zijn (a–z, 0–9, koppelteken).",
    loadError: "Uitgever-instellingen laden mislukt: {{message}}",
    bundleTitle: "Uitgeverconfiguratiebundel",
    bundleShow: "Bundel tonen",
    bundleHide: "Bundel verbergen",
    bundleHint:
      "De gehoste uitgever leest zijn configuratie uit bestanden, niet tijdens runtime. Commit deze naar de ops-repo van de uitgever (openid4vc-poc-ops) en deploy opnieuw zodat deze instantie de onderstaande credentials en vertalingen serveert.",
    bundleError: "De uitgeverbundel kon niet worden gegenereerd.",
    bundleIssuer: "conf/issuer/{{instance}}.json",
    bundleDid: "conf/dids/{{instance}}-did.json",
    bundleMetadata: "conf/metadata/{{instance}}.json",
    bundleVct: "conf/vct/{{name}}.json",
  },
  walletUnit: {
    title: "Attestatie van de wallet-unit",
    intro:
      "Als walletprovider attesteert deze omgeving de wallet-unit van de organisatie aan uitgevers en andere zakelijke wallets (WE BUILD CS-05). Elke attestatie is kort geldig en wordt één keer gebruikt. Intrekken van de unit maakt elke attestatie die eraan is uitgegeven ongeldig.",
    states: {
      notIssued: "Nog niet uitgegeven",
      active: "Actief",
      revoked: "Ingetrokken",
    },
    reasons: {
      owner_request: "Verzoek van de organisatie",
      key_compromise: "Sleutel gecompromitteerd",
      cessation: "Bedrijf beëindigd (eigenaar-identificatie ingetrokken)",
      provider_delisted: "Aanbieder staat niet op de vertrouwde lijst",
    },
    delistedHint:
      "De aanbieder van deze business wallet staat niet op de vertrouwde lijst van wallet-aanbieders, dus de geldigheid van elke wallet van deze aanbieder is ingetrokken. Je kunt je gegevens nog bekijken en exporteren. Uitgevers kunnen attestaties van deze wallet intrekken. Zodra de aanbieder weer op de lijst staat, krijgt deze wallet vanzelf een nieuwe wallet-unit.",
    ceasedHint:
      "De uitgever heeft de eigenaar-identificatie van deze organisatie ingetrokken omdat het bedrijf is beëindigd. De wallet is ingetrokken en er kan geen nieuwe wallet-unit worden geactiveerd.",
    loadError: "De wallet-unit kon niet worden geladen: {{message}}",
    createdAt: "Unit aangemaakt",
    issuedCount: "Uitgegeven attestaties",
    lastIssuedAt: "Laatst uitgegeven",
    revokedAt: "Ingetrokken",
    reason: "Reden",
    revoke: "Wallet-unit intrekken",
    confirmRevoke:
      "Elke attestatie die aan deze wallet-unit is uitgegeven wordt ongeldig, en er worden geen nieuwe uitgegeven tot je een nieuwe unit activeert. Intrekken?",
    activateHint:
      "Activeer een nieuwe wallet-unit om weer attestaties uit te geven. De sleutels mogen niet de gecompromitteerde zijn.",
    activate: "Nieuwe wallet-unit activeren",
    keysInHsm: "Sleutels in HSM · {{levels}}",
    actionError: "De bewerking is mislukt: {{message}}",
  },
  wscaWallet: {
    title: "Houder-wallet (WSCA)",
    intro:
      "Deze organisatie bewaart ontvangen attestaties in haar eigen wallet-provideraccount. Houder-bindingssleutels bevinden zich in de HSM van de wallet-provider onder exclusieve controle (SECDSA); de privésleutel verlaat deze nooit.",
    notConfigured:
      "WSCA-ondersteunde houder-binding is niet ingeschakeld op deze deployment.",
    loadError: "De walletstatus laden mislukt: {{message}}",
    statusActivated: "Geactiveerd",
    accountId: "Account",
    certificateId: "Certificaat",
    activatedAt: "Geactiveerd",
    rotatedAt: "Laatst geroteerd",
    activateHint:
      "Stel een geheim in om de wallet te activeren. Het wordt versleuteld opgeslagen en autonoom gebruikt om houder-bindingsbewijzen te ondertekenen; je voert het alleen opnieuw in om te roteren.",
    secret: "Geheim",
    confirmSecret: "Geheim bevestigen",
    secretHint: "Minimaal 5 cijfers.",
    secretInvalid: "Het geheim moet minimaal 5 cijfers bevatten.",
    secretMismatch: "De geheimen komen niet overeen.",
    activate: "Wallet activeren",
    activating: "Activeren…",
    rotateTitle: "Geheim roteren",
    rotateHint:
      "Vervang de sleutel van het walletcertificaat door een nieuw geheim. Het account (en de bewaarde credentials) blijven behouden.",
    currentSecret: "Huidig geheim",
    newSecret: "Nieuw geheim",
    currentRequired: "Het huidige geheim is vereist.",
    rotate: "Geheim roteren",
    rotating: "Roteren…",
    actionError: "De bewerking is mislukt: {{message}}",
  },
  themeSettings: {
    title: "Wallet-thema",
    intro:
      "Geef de wallet van deze organisatie een eigen uiterlijk. Stel de merkkleuren in en eventueel de navigatiekleuren (om de zijbalk en bovenbalk te onderscheiden van het werkoppervlak), het bredere palet en het tekstlettertype; het logo vervangt het Yivi-woordmerk. Kleuren blijven automatisch leesbaar (WCAG AA) in zowel de lichte als donkere modus. Laat een veld leeg om de standaard te behouden.",
    brandGroup: "Merk",
    navGroup: "Navigatie (optioneel)",
    paletteGroup: "Palet (optioneel)",
    typographyGroup: "Typografie (optioneel)",
    logoGroup: "Logo",
    primaryColor: "Primaire kleur",
    accentColor: "Accentkleur",
    sidebarColor: "Zijbalk-achtergrond",
    topbarColor: "Bovenbalk-achtergrond",
    textColor: "Tekstkleur",
    surfaceColor: "Werkoppervlak",
    borderColor: "Randkleur",
    linkColor: "Linkkleur",
    successColor: "Succeskleur",
    warningColor: "Waarschuwingskleur",
    errorColor: "Foutkleur",
    font: "Tekstlettertype",
    logo: "Logo",
    logoChoose: "Bestand kiezen",
    logoRemove: "Verwijderen",
    logoHint: "PNG, JPEG, GIF, WebP of SVG, tot 512 KB.",
    logoTypeInvalid:
      "Het logo moet een PNG-, JPEG-, GIF-, WebP- of SVG-afbeelding zijn.",
    logoTooLarge: "Het logo mag maximaal 512 KB zijn.",
    reset: "Herstellen",
    colorInvalid: "Kleuren moeten een hexwaarde zijn zoals #1d4e89.",
    contrastFail:
      "De primaire kleur haalt slechts {{ratio}}:1 ten opzichte van tekst; kies een donkerder of lichtere kleur voor minimaal 4,5:1 (WCAG AA).",
    preview: "Voorbeeld",
    previewButton: "Voorbeeldknop",
    logoPreviewAlt: "Logovoorbeeld",
    loadError: "Wallet-thema laden mislukt: {{message}}",
    saveError: "Wallet-thema opslaan mislukt: {{message}}",
  },
  mailTemplates: {
    title: "E-mailteksten",
    intro:
      "Stel de e-mail die deze organisatie verstuurt samen uit blokken. Elk bericht heeft een eigen indeling per taal, en een bericht dat je niet hebt aangepast gebruikt de standaardindeling. De huisstijl komt uit het tabblad Wallet-thema. De verificatiemail neemt kleur en logo uit het tabblad Huisstijl, als die zijn ingesteld.",
    language: "Taal",
    message: "Bericht",
    status: "Status",
    edit: "Aanpassen",
    backToList: "E-mailteksten",
    customized: "Aangepast",
    default: "Standaard",
    variables: "Variabelen",
    variablesHint:
      "Klik op een variabele om die toe te voegen waar je het laatst typte. Alleen deze worden voor dit bericht ingevuld.",
    fields: {
      subject: "Onderwerp",
      preheader: "Voorbeeldregel",
    },
    layout: "Indeling",
    blocks: {
      logo: "Logo",
      heading: "Kop",
      paragraph: "Alinea",
      button: "Knop",
      qr: "QR-code",
      divider: "Scheidingslijn",
      footer: "Voettekst",
    },
    blockFields: {
      text: "Tekst",
      label: "Knoptekst",
      url: "Knoplink",
      linkFallback: "Introductie bij de link",
    },
    blockHints: {
      logo: "Toont de organisatienaam in de huisstijl van de e-mail.",
      divider: "Een horizontale lijn tussen blokken.",
    },
    kinds: {
      credential_offer: "Credential uitgegeven",
      credential_revoked: "Credential ingetrokken",
      event_notification: "Melding van een gebeurtenis",
      identity_overdue: "Identiteit verlopen",
      identity_proofing_requested: "Identiteitsverificatie gevraagd",
      identity_reminder: "Herinnering identiteit",
      identity_requested: "Identificatie aangevraagd",
      mandate_granted: "Mandaat gegeven",
      mandate_revoked: "Mandaat ingetrokken",
      invitation: "Uitnodiging voor lidmaatschap",
      postguard_file: "Versleuteld bestand",
      signature_declined: "Ondertekening geweigerd",
      signature_requested: "Ondertekenverzoek",
      signed_document: "Ondertekend document",
      smtp_test: "SMTP-test",
      vog_expired: "VOG verlopen",
      vog_reminder: "Herinnering VOG",
      vog_requested: "VOG aangevraagd",
    },
    kindDescriptions: {
      credential_offer:
        "Gaat naar een persoon als deze organisatie een credential aan die persoon uitgeeft.",
      credential_revoked:
        "Verstuurd naar een persoon wanneer deze organisatie een uitgegeven credential intrekt, met de reden.",
      event_notification:
        "Gaat naar de beheerders van deze organisatie als er iets gebeurt waarop zij zich hebben geabonneerd.",
      identity_overdue:
        "Gaat naar een lid waarvan de heridentificatietermijn is verstreken, volgens het herinneringsritme.",
      identity_proofing_requested:
        "Verstuurd naar een persoon als een lid vraagt de identiteit te verifiëren met document en gezicht.",
      identity_reminder:
        "Gaat naar een lid vóór het verstrijken van de heridentificatietermijn.",
      identity_requested:
        "Gaat naar een lid als een beheerder vraagt om de identiteit nu opnieuw te bevestigen.",
      mandate_granted:
        "Naar een lid dat een mandaat heeft gekregen, met een link naar de business wallet.",
      mandate_revoked:
        "Naar een lid van wie een mandaat is ingetrokken, met de reden als die is gegeven.",
      invitation:
        "Gaat naar iemand die is uitgenodigd om lid te worden van deze organisatie.",
      postguard_file:
        "Gaat naar de ontvanger van een versleuteld bestand, als deze organisatie via de eigen SMTP-server mailt.",
      signature_declined:
        "Gaat naar de aanvrager van een verzoek als een geselecteerde ondertekenaar weigert te tekenen.",
      signature_requested:
        "Gaat naar een lid dat is geselecteerd om een document mede te ondertekenen, met een link naar de ondertekenpagina.",
      signed_document:
        "Gaat naar een ontvanger met het voltooide, mede-ondertekende document als PDF-bijlage.",
      smtp_test:
        "De test die een beheerder verstuurt om de SMTP-instellingen te controleren.",
      vog_expired: "Gaat naar een lid van wie de VOG is verlopen.",
      vog_reminder: "Gaat naar een lid vóór het verlopen van de VOG.",
      vog_requested:
        "Gaat naar een lid als een beheerder vraagt nu een VOG in te dienen.",
    },
    locales: {
      en: "Engels",
      nl: "Nederlands",
    },
    addBlock: "Blok toevoegen",
    removeBlock: "Blok {{number}} verwijderen",
    moveBlockUp: "Blok {{number}} omhoog verplaatsen",
    moveBlockDown: "Blok {{number}} omlaag verplaatsen",
    qrFields: {
      url: "Link van de QR-code",
      label: "Onderschrift (optioneel)",
    },
    qrHint:
      "De QR-code bevat één linkvariabele of een volledig https://-adres. Gebruik dezelfde link als een knop, zodat beide dezelfde pagina openen.",
    buttonHint:
      "De knoplink is één linkvariabele of een volledig https://-adres. De introductie is de korte regel boven de kale link onder de knop.",
    preview: "Voorbeeld",
    previewSubject: "Onderwerp:",
    previewFrameTitle: "Weergegeven bericht",
    previewEmpty: "Vernieuw het voorbeeld om het bericht te zien.",
    previewBlocked:
      "Herstel de velden hierboven om je wijzigingen te bekijken.",
    refreshPreview: "Voorbeeld vernieuwen",
    showText: "Platte tekst",
    showHtml: "Weergegeven",
    revert: "Terug naar standaard",
    revertTitle: "Deze tekst terugzetten?",
    revertConfirm:
      "Voor dit bericht en deze taal wordt weer de standaardtekst gebruikt. Jouw versie wordt niet bewaard.",
    sendTest: "Test versturen",
    sendTestHint:
      "Verstuurt dit bericht met voorbeeldwaarden, zodat je het in een inbox kunt bekijken.",
    testRecipient: "E-mailadres van de ontvanger",
    send: "Test versturen",
    testNotConfigured:
      "Stel de SMTP-instellingen in en sla ze op voordat je een test verstuurt.",
    testError: "Kon de test niet versturen: {{message}}",
    problems: {
      unknownPlaceholder:
        "{{placeholder}} is geen variabele van dit bericht en wordt dus niet ingevuld.",
      malformedPlaceholder:
        "Een van de variabelen is verkeerd geschreven. Zet twee accolades om de naam, zonder spaties erin.",
      required: "Dit veld is verplicht.",
      buttonUrlShape:
        "Gebruik één linkvariabele op zichzelf, of een volledig https://-adres.",
      noBlocks: "Voeg minstens één blok toe aan de indeling.",
      needsContent: "De indeling heeft minstens één kop of alinea nodig.",
      tooManyBlocks: "Een indeling kan maximaal {{max}} blokken hebben.",
    },
    loadError: "Kon de e-mailteksten niet laden: {{message}}",
    saveError: "Kon de tekst niet opslaan: {{message}}",
    resetError: "Kon de tekst niet terugzetten: {{message}}",
    previewError: "Kon het voorbeeld niet weergeven: {{message}}",
  },
  emailSettings: {
    title: "E-mailbezorging",
    subtitle: "SMTP-instellingen voor credential-offers en notificaties",
    adminOnly:
      "Alleen organisatiebeheerders kunnen e-mailinstellingen beheren.",
    loadError: "E-mailinstellingen laden mislukt: {{message}}",
    heading: "SMTP-server",
    description:
      "Configureer de SMTP-server die wordt gebruikt om credential-offers en notificaties namens deze organisatie te bezorgen.",
    host: "Host",
    hostPlaceholder: "bijv. smtp.example.com",
    port: "Poort",
    username: "Gebruikersnaam",
    usernameOAuthHint:
      "De mailbox waarvandaan wordt verstuurd. Laat leeg om het afzenderadres te gebruiken.",
    secret: "Wachtwoord",
    secretPlaceholder: "SMTP-wachtwoord",
    secretUnchanged: "Laat leeg om het huidige wachtwoord te behouden",
    authMechanism: "Authenticatie",
    authMechanisms: {
      plain: "Gebruikersnaam en wachtwoord",
      xoauth2: "Microsoft 365 (OAuth2)",
    },
    xoauth2Hint:
      "Microsoft 365 gebruikt smtp.office365.com op poort 587. Basisauthenticatie staat bij de meeste tenants uit, dus e-mail wordt verstuurd met een accesstoken in plaats van een wachtwoord.",
    tenantId: "Directory- (tenant-)ID",
    tenantIdPlaceholder: "bijv. 00000000-0000-0000-0000-000000000000",
    clientId: "Toepassings- (client-)ID",
    clientIdPlaceholder: "bijv. 11111111-1111-1111-1111-111111111111",
    clientSecret: "Clientgeheim",
    clientSecretPlaceholder: "Waarde van het clientgeheim",
    clientSecretUnchanged: "Laat leeg om het opgeslagen geheim te behouden",
    appRegistrationHint:
      "Registreer een toepassing in Microsoft Entra ID, geef die de Office 365 Exchange Online-permissie SMTP.SendAsApp met beheerderstoestemming, en sta toe dat die verstuurt namens de mailbox hierboven.",
    credentialsRequired:
      "Vul de tenant-ID en de toepassings- (client-)ID in voordat je versturen inschakelt.",
    clientSecretRequired:
      "Vul een clientgeheim in voordat je versturen inschakelt.",
    fromName: "Afzendernaam",
    fromNamePlaceholder: "bijv. Acme B.V.",
    fromAddress: "Afzenderadres",
    fromAddressPlaceholder: "bijv. no-reply@example.com",
    enabled: "E-mail via deze server versturen",
    saveError: "E-mailinstellingen opslaan mislukt: {{message}}",
    testHeading: "Een test-e-mail versturen",
    testDescription:
      "Verstuur een testbericht om te bevestigen dat de SMTP-instellingen kloppen.",
    testPlaceholder: "jij@example.com",
    sendTest: "Test versturen",
    testNotConfigured:
      "Configureer en sla de SMTP-instellingen op voordat je een test verstuurt.",
    testError: "Test-e-mail versturen mislukt: {{message}}",
  },
  slackSettings: {
    loadError: "Slack-instellingen laden mislukt: {{message}}",
    heading: "Slack-webhook",
    description:
      "Gebeurtenissen waarop deze organisatie zich heeft geabonneerd worden via een incoming webhook in een Slack-kanaal geplaatst. Maak er een aan in Slack en plak de URL hier.",
    webhookUrl: "Webhook-URL",
    webhookPlaceholder: "https://hooks.slack.com/services/…",
    webhookUnchanged: "Laat leeg om de huidige webhook-URL te behouden",
    webhookStored:
      "Er is een webhook-URL opgeslagen. Die wordt als geheim behandeld en na het opslaan niet meer getoond.",
    enabled: "Notificaties naar deze webhook versturen",
    enabledNeedsWebhook: "Voeg eerst een webhook-URL toe.",
    remove: "Webhook verwijderen",
    saveError: "Slack-instellingen opslaan mislukt: {{message}}",
    noEncryptionKey:
      "Deze omgeving heeft geen Slack-encryptiesleutel, dus een webhook-URL kan niet worden opgeslagen. Vraag de beheerder er een in te stellen.",
    testHeading: "Een testnotificatie versturen",
    testDescription:
      "Verstuur een testbericht om te bevestigen dat het in het juiste kanaal aankomt.",
    sendTest: "Testnotificatie versturen",
    testNotConfigured:
      "Sla eerst een webhook-URL op en zet versturen aan voordat je een test verstuurt.",
    testRefused:
      "Slack heeft de testnotificatie niet geaccepteerd: {{message}}",
    testError: "Testnotificatie versturen mislukt: {{message}}",
  },
  teamsSettings: {
    loadError: "Microsoft Teams-instellingen laden mislukt: {{message}}",
    heading: "Microsoft Teams-webhook",
    description:
      "Gebeurtenissen waarop deze organisatie zich heeft geabonneerd worden via een webhook in een Teams-kanaal geplaatst. Maak er een aan in Teams en plak de URL hier.",
    webhookUrl: "Webhook-URL",
    webhookPlaceholder: "https://…webhook.office.com/webhookb2/…",
    webhookHint:
      "Beide soorten URL werken: een Workflows-webhook (logic.azure.com of powerplatform.com) en een oudere connector-webhook (webhook.office.com).",
    webhookUnchanged: "Laat leeg om de huidige webhook-URL te behouden",
    webhookStored:
      "Er is een webhook-URL opgeslagen. Die wordt als geheim behandeld en na het opslaan niet meer getoond.",
    enabled: "Notificaties naar deze webhook versturen",
    enabledNeedsWebhook: "Voeg eerst een webhook-URL toe.",
    remove: "Webhook verwijderen",
    saveError: "Microsoft Teams-instellingen opslaan mislukt: {{message}}",
    noEncryptionKey:
      "Deze omgeving heeft geen Microsoft Teams-encryptiesleutel, dus een webhook-URL kan niet worden opgeslagen. Vraag de beheerder er een in te stellen.",
    testHeading: "Een testnotificatie versturen",
    testDescription:
      "Verstuur een testbericht om te bevestigen dat het in het juiste kanaal aankomt.",
    sendTest: "Testnotificatie versturen",
    testNotConfigured:
      "Sla eerst een webhook-URL op en zet versturen aan voordat je een test verstuurt.",
    testRefused:
      "Microsoft Teams heeft de testnotificatie niet geaccepteerd: {{message}}",
    testError: "Testnotificatie versturen mislukt: {{message}}",
  },
  cscSettings: {
    loadError:
      "Kon de instellingen van de ondertekenprovider niet laden: {{message}}",
    heading: "CSC-ondertekenprovider",
    description:
      "Documenten worden ondertekend via een ondertekenprovider die de Cloud Signature Consortium (CSC) API v2 spreekt. De ingebouwde ondertekendienst werkt zonder instellen; verbind in plaats daarvan met een externe QTSP om gekwalificeerde handtekeningen te maken.",
    providerKind: "Provider",
    kinds: {
      yivi: "Ingebouwde ondertekendienst (aanbevolen)",
      sample: "Voorbeeld-QTSP (zelf gehost)",
      custom: "Eigen CSC-endpoint",
    },
    sampleHint:
      "De voorbeeldprovider is de meegeleverde referentie-QTSP. Start hem met `docker compose --profile signer up`; hij draait op http://localhost:8085.",
    builtInHint:
      "De eigen ondertekendienst van de wallet, en de standaard. Ondertekenaars identificeren zich met de Yivi-app, met hun paspoort, identiteitskaart, verblijfsvergunning of geregistreerde persoonsgegevens (BRP), en ondertekenen met een geavanceerde elektronische handtekening. Er valt niets in te stellen.",
    builtInUnavailable:
      "Deze omgeving draait de ingebouwde ondertekendienst niet. Kies een andere provider.",
    baseUrl: "CSC-basis-URL",
    baseUrlPlaceholder: "https://qtsp.example.org",
    clientId: "OAuth-client-ID",
    clientIdPlaceholder: "Client-ID geregistreerd bij de QTSP",
    clientIdHint:
      "De OAuth-client waarmee de wallet ondertekenen autoriseert. Niet nodig voor de verbindingstest.",
    clientSecret: "OAuth-clientgeheim",
    secretPlaceholder: "Waarde van het clientgeheim",
    secretUnchanged: "Laat leeg om het opgeslagen geheim te behouden",
    secretStored:
      "Er is een clientgeheim opgeslagen. Het wordt als geheim behandeld en na opslaan niet meer getoond.",
    secretHint:
      "Versleuteld opgeslagen. Nodig voor het ondertekenen, niet voor de verbindingstest.",
    enabled: "Deze ondertekenprovider inschakelen",
    enabledNeedsUrl: "Voer eerst een CSC-basis-URL in.",
    noEncryptionKey:
      "Deze omgeving heeft geen CSC-versleutelingssleutel, dus een clientgeheim kan niet worden opgeslagen. Vraag de beheerder om CSC_ENCRYPTION_KEY in te stellen.",
    saveError:
      "Kon de instellingen van de ondertekenprovider niet opslaan: {{message}}",
    testHeading: "Verbinding testen",
    testDescription:
      "Roept /csc/v2/info van de provider aan om te bevestigen dat het endpoint bereikbaar is en CSC v2 spreekt.",
    testConnection: "Verbinding testen",
    testNotConfigured: "Sla eerst een CSC-basis-URL op voordat je test.",
    testOk: "Verbonden met {{name}} (CSC {{specs}}).",
    testFailed: "Het CSC-endpoint accepteerde de verbinding niet: {{message}}",
    testError: "Kon de verbinding niet testen: {{message}}",
  },
  departments: {
    heading: "Afdelingen",
    description: "Organiseer leden in afdelingen binnen je organisatie.",
    namePlaceholder: "bijv. Engineering",
    add: "Afdeling toevoegen",
    adding: "Toevoegen…",
    empty: "Nog geen afdelingen.",
    loadError: "Afdelingen laden mislukt: {{message}}",
    save: "Opslaan",
    rename: "Hernoemen",
    delete: "Verwijderen",
    nameTaken: "Er bestaat al een afdeling met die naam.",
    inUse: "Deze afdeling heeft nog leden. Wijs ze eerst opnieuw toe.",
    error: "Er is iets misgegaan: {{message}}",
  },
  euPoa: {
    issue: "Uitgeven als EU-volmacht",
    title: "Uitgeven als EU-volmacht",
    intro:
      "Geeft {{attorney}} een ondertekende EU-volmacht (EU-PoA) die diegene buiten deze wallet kan laten zien. Elke bevoegdheid wordt een eigen credential. Trek je het mandaat in, dan worden ze ook ingetrokken.",
    loading: "Laden wat de wallet al weet…",
    loadError: "Kon het mandaat niet laden: {{message}}",
    submit_one: "1 credential uitgeven",
    submit_other: "{{count}} credentials uitgeven",
    submitNone: "Uitgeven",
    powers: {
      legend: "Bevoegdheden",
      hint: "De EU-volmacht kent alleen deze zes bevoegdheden. Per bevoegdheid wordt één credential uitgegeven.",
      formation: "Vennootschappen oprichten",
      constitution: "De akte van oprichting en de statuten wijzigen",
      branches: "Bijkantoren inschrijven en sluiten",
      conversions: "Grensoverschrijdende omzettingen",
      mergers: "Grensoverschrijdende fusies",
      divisions: "Grensoverschrijdende splitsingen",
    },
    principal: {
      heading: "Volmachtgever (principal)",
      explain:
        "De persoon die deze bevoegdheid namens het bedrijf geeft: jij, als verlener van het mandaat.",
    },
    attorney: {
      heading: "Gevolmachtigde (attorney)",
      explain:
        "De persoon die deze bevoegdheid krijgt en het credential houdt. Geen advocaat: de EU-volmacht noemt de gevolmachtigde attorney.",
    },
    company: {
      heading: "Bedrijf",
      legalName: "Statutaire naam",
      euid: "EUID",
      legalForm: "Rechtsvorm",
      legalFormHint: "Bijvoorbeeld B.V. of N.V.",
      registerName: "Handelsregister",
      registerLocation: "Vestigingsplaats register",
      registeredOffice: "Statutaire zetel",
      jurisdiction: "Land van oprichting",
      countryHint: "Landcode van twee letters, bijvoorbeeld NL.",
    },
    person: {
      name: "Naam",
      dateOfBirth: "Geboortedatum",
      placeOfBirth: "Geboorteplaats",
      documentKind: "Identiteitsbewijs",
      documentNumber: "Documentnummer",
      fullAddress: "Woonadres",
    },
    source: {
      register: "Uit het KVK-register",
      identity: "Uit de identiteitscontrole",
      account: "Uit het account",
      org: "Uit de organisatie",
    },
    documentKinds: {
      passport: "Paspoort",
      national_id_card: "Identiteitskaart",
      residence_permit: "Verblijfsvergunning",
      driving_license: "Rijbewijs",
    },
    terms: {
      heading: "Voorwaarden",
      substitution: "Mag de gevolmachtigde deze bevoegdheid doorgeven?",
      substitutions: {
        not_allowed: "Nee",
        allowed: "Ja",
      },
      validUntil: "Geldig tot",
      validUntilHint: "Hooguit tot het mandaat afloopt.",
      validUntilMandate: "Hooguit tot het mandaat afloopt op {{date}}.",
      signingPlace: "Plaats van ondertekening",
      applicableLaw: "Toepasselijk recht",
    },
    delivery: "Het aanbod wordt naar de gevolmachtigde gemaild.",
    blockers: {
      mandate_not_active:
        "Dit mandaat is niet meer actief en kan dus niet worden uitgegeven.",
      attorney_not_member: "De houder is geen lid meer van deze organisatie.",
      attorney_not_verified:
        "De houder heeft de identiteit nog niet geverifieerd. De EU-volmacht moet overeenkomen met het identiteitsbewijs, dus eerst verifiëren.",
      attorney_identity_blocked:
        "De identiteitsbevestiging van de houder is verlopen. Die moet opnieuw worden bevestigd voordat de houder credentials kan ontvangen.",
      eu_poa_template_missing:
        "Importeer eerst het EU-PoA-rulebook onder Attestaties en maak er een sjabloon voor.",
    },
    errors: {
      required: "Vul dit in.",
      powerRequired: "Kies minstens één bevoegdheid.",
      notInFuture: "Het einde moet na vandaag liggen.",
      afterMandate: "Het einde kan niet na het einde van het mandaat liggen.",
      notGrantor: "Alleen wie dit mandaat heeft verleend kan het uitgeven.",
      authorityRequired:
        "Je mag geen bevoegdheden meer uitgeven voor deze organisatie.",
      other: "Er ging iets mis: {{message}}",
    },
    issued: "EU-volmacht",
  },
  myAuthority: {
    heading: "Jouw bevoegdheid",
    director:
      "Het handelsregister noemt je als bestuurder, dus je mag namens deze organisatie handelen en mandaten geven.",
    manage: "Mandaten beheren",
    grantedBy: "gegeven door {{name}}",
    claimIntro:
      "Sta je als bestuurder in het handelsregister? Claim je plek om namens deze organisatie te handelen. We controleren dit met je geverifieerde naam en geboortedatum.",
    claim: "Dit ben ik",
    errors: {
      mismatch:
        "Je geverifieerde naam of geboortedatum komt niet overeen met deze bestuurder in het handelsregister.",
      notVerified:
        "Verifieer eerst je identiteit in deze organisatie en claim daarna je plek.",
      claimed:
        "Deze plek is al geclaimd, of je hebt er in deze organisatie al een.",
      other: "Kon deze plek niet claimen: {{message}}",
    },
  },
  mandates: {
    heading: "Mandaatregister",
    description:
      "Wie namens deze organisatie mag handelen, en binnen welke grenzen. Ingetrokken en verlopen mandaten blijven in de lijst staan, zodat het register de hele geschiedenis houdt.",
    grant: "Mandaat verlenen",
    grantTitle: "Een mandaat verlenen",
    revoke: "Intrekken",
    revokeTitle: "Een mandaat intrekken",
    empty: "Er zijn nog geen mandaten verleend.",
    loadError: "Mandaatregister laden mislukt: {{message}}",
    delegatedFrom: "Gedelegeerd uit het mandaat van {{holder}}",
    grantorGone: "Account verwijderd",
    validityFrom: "Vanaf {{from}}, zonder einddatum",
    validityRange: "{{from}} tot {{until}}",
    revokeIntro:
      "Hiermee eindigt het mandaat van {{holder}} ({{type}}). Het register houdt de regel, gemarkeerd als ingetrokken.",
    cascadeWarning_one: "Eén mandaat dat hieruit is gedelegeerd eindigt mee:",
    cascadeWarning_other:
      "{{count}} mandaten die hieruit zijn gedelegeerd eindigen mee:",
    cascadeSeparator: ", ",
    jointAuthorityNote:
      "Het register vermeldt je als bestuurder die alleen samen met een ander kan handelen, dus je kunt niet zelfstandig een mandaat verlenen. Samen verlenen is nog niet gebouwd. Tot die tijd laat dit scherm je alleen het register zien.",
    noAuthorityNote:
      "Verlenen en intrekken is voor een wettelijk vertegenwoordiger uit het handelsregister, of voor de houder van een actief organisatiebreed volledig mandaat. Beheerder zijn is daarvoor geen grondslag.",
    columns: {
      holder: "Houder",
      grantedBy: "Verleend door",
      type: "Soort",
      scope: "Bereik",
      validity: "Geldigheid",
      status: "Status",
      actions: "Acties",
    },
    types: {
      full: "Volledig",
      administrative: "Administratief",
    },
    typeHints: {
      full: "Namens de organisatie handelen in het algemeen.",
      administrative:
        "Rollen en verantwoordelijkheden toewijzen binnen het bereik.",
    },
    scopes: {
      organization: "Hele organisatie",
      department: "Eén afdeling",
    },
    statuses: {
      pending: "Nog niet begonnen",
      active: "Actief",
      revoked: "Ingetrokken",
      expired: "Verlopen",
    },
    form: {
      grantee: "Houder",
      granteeHint: "De houder moet lid zijn van deze organisatie.",
      granteeRequired: "Kies wie het mandaat houdt.",
      selectGrantee: "Kies een lid",
      type: "Soort",
      scope: "Bereik",
      scopeHint:
        "Een mandaat geldt voor de hele organisatie of voor één afdeling. Beperken tot één resourcedomein kan nog niet.",
      selectDepartment: "Kies een afdeling",
      departmentRequired: "Kies de afdeling waartoe het mandaat beperkt is.",
      validFrom: "Geldig vanaf",
      validFromHint: "Laat leeg om nu te beginnen.",
      validUntil: "Geldig tot",
      validUntilHint: "Laat leeg voor geen einddatum.",
      emptyWindow: "Het einde moet na het begin liggen.",
      endInPast: "Het einde moet in de toekomst liggen.",
      when: "Wanneer het ingaat",
      immediately: "Direct",
      onADate: "Op een datum",
      effectiveAt: "Ingaand op",
      effectiveAtHint:
        "Het mandaat blijft tot dan actief en verloopt vanzelf. Moet in de toekomst liggen.",
      effectiveAtRequired: "Kies wanneer de intrekking ingaat.",
      effectiveAtPast:
        "Dat moment is al voorbij. Kies een later moment, of kies Direct.",
      reason: "Reden (optioneel)",
      reasonHint: "Wordt met de intrekking in het auditlog vastgelegd.",
    },
    errors: {
      granteeNotMember: "Die persoon is geen lid van deze organisatie.",
      departmentNotFound: "Die afdeling bestaat niet meer.",
      overDelegation:
        "Een gedelegeerd mandaat kan niet verder gaan dan het mandaat waaruit het is gesneden. Kies een lagere soort, houd dezelfde afdeling aan, of maak de geldigheid korter.",
      authorityRequired: "Je mag dit mandaat niet beheren.",
      inactive: "Dit mandaat is al geëindigd en kan niet worden ingetrokken.",
      notFound: "Dit mandaat bestaat niet meer.",
      withdrawn:
        "Je eigen mandaat voor deze organisatie is niet meer actief, dus het register is voor jou gesloten. Een wettelijk vertegenwoordiger kan je een nieuw mandaat verlenen.",
      other: "Er is iets misgegaan: {{message}}",
    },
  },
  adminDashboard: {
    title: "Platformbeheer",
    subtitle: "Beheer organisaties in de hele deployment",
    stats: {
      organizations: "Organisaties",
      organizationsHint: "Totaal in deze deployment",
    },
    viewAll: "Alle organisaties bekijken",
  },
  walletReadOnly: {
    suspended:
      "Deze wallet is geschorst. Je kunt alles erin lezen en exporteren, maar er kan niets nieuws worden verstuurd, aangevraagd, uitgegeven of ondertekend.",
    revoked:
      "Deze wallet is ingetrokken. Je kunt alles erin lezen en exporteren, maar er kan niets nieuws worden verstuurd, aangevraagd, uitgegeven of ondertekend.",
  },
  testMode: {
    banner:
      "Testmodus: identiteitscontroles in deze organisatie zijn testsessies, gescheiden van de echte.",
    label: "Test",
    live: "Live",
    hostedNotice: "Testsessie: {{organization}} test deze controle.",
    column: "Modus",
    switchToTest: "Naar testmodus",
    switchToLive: "Live zetten",
    confirmTestTitle: "{{name}} in testmodus zetten?",
    confirmTestMessage:
      "Nieuwe identiteitscontroles worden testsessies. De echte sessies zijn verborgen tot de organisatie weer live is; er wordt niets verwijderd.",
    confirmLiveTitle: "{{name}} live zetten?",
    confirmLiveMessage:
      "Nieuwe identiteitscontroles zijn weer echt. De testsessies worden verborgen en komen terug als de organisatie weer in testmodus gaat; de bewaartermijn verwijdert ze nog steeds op tijd.",
  },
  allOrganizations: {
    title: "Organisaties",
    count_one: "{{count}} organisatie",
    count_other: "{{count}} organisaties",
    searchPlaceholder: "Organisaties zoeken",
    loadError: "Organisaties laden mislukt: {{message}}",
    columnOrganization: "Organisatie",
    columnKvk: "KVK-nummer",
    columnActions: "Acties",
    noMatch: "Geen organisaties komen overeen met je zoekopdracht.",
    none: "Geen organisaties gevonden.",
    create: "Organisatie aanmaken",
    delete: "Organisatie verwijderen",
    confirmDelete:
      "“{{name}}” verwijderen? Hiermee worden de organisatie en al haar leden, uitnodigingen, wallet en berichten definitief verwijderd.",
  },
  rootEmpty: {
    title: "Nog geen organisaties",
    body: "Je bent geen lid van een organisatie. Neem contact op met je beheerder om toegang te krijgen.",
  },
  credentialRequests: {
    title: "Gegevensverzoeken",
    subtitle:
      "Vraag andere organisaties via veilige bezorging om gegevens, en beslis over wat zij van u vragen.",
    newRequest: "Gegevens opvragen",
    adminOnly:
      "Alleen beheerders kunnen gegevensverzoeken zien en erover beslissen.",
    loadError: "Gegevensverzoeken konden niet worden geladen: {{message}}",
    tabs: {
      incoming: "Ontvangen",
      sent: "Verzonden",
    },
    incoming: {
      description:
        "Andere organisaties die uw organisatie om gegevens vragen. Goedkeuren deelt precies wat zij vroegen, uit de attestaties die uw organisatie bezit. De aanvrager wordt genoemd zoals zijn certificaat hem noemt.",
      empty: "Er wachten geen verzoeken op een beslissing.",
      pending: "Wacht op beslissing",
      expires: "Verloopt {{when}}",
      shares: "Deelt: {{claims}}",
      sharesNoClaims: "Deelt dat uw organisatie deze attestatie bezit",
      approve: "Goedkeuren en delen",
      decline: "Weigeren",
      confirmApprove:
        "De gevraagde gegevens delen met {{verifier}}? Dit kan niet ongedaan worden gemaakt.",
      confirmDecline:
        "Het verzoek van {{verifier}} weigeren? Er wordt niets gedeeld.",
    },
    sent: {
      empty: "Uw organisatie heeft nog geen gegevens opgevraagd.",
      to: "Aan {{recipient}}",
      fetched: "geopend door de wallet van de ontvanger",
      notFetched: "nog niet ontvangen",
      asked: "Gevraagd: {{claims}}",
      noClaims: "Alleen de attestatie zelf gevraagd, geen gegevens",
      issuer: "Uitgever",
      status: {
        sent: "Wacht op antwoord",
        completed: "Beantwoord",
        failed: "Mislukt",
        expired: "Verlopen",
      },
      failure: {
        qerdsSendFailed: "Het verzoek kon niet worden bezorgd.",
        verificationFailed:
          "Het antwoord kon niet worden geverifieerd; er is niets bewaard.",
        incompleteResponse:
          "Het antwoord bevatte niet alle gevraagde attestaties.",
      },
    },
    form: {
      title: "Gegevens opvragen",
      from: "Van",
      fromDefault: "Standaardadres",
      recipient: "Adres van de ontvanger",
      recipientPlaceholder: "organisatie@qerds.example",
      credentials: "Attestaties",
      vct: "Type attestatie",
      vctPlaceholder: "Type attestatie, bijv. nl.kvk.registration",
      claims: "Gegevens",
      claimsPlaceholder: "Gegevens, gescheiden door komma's (optioneel)",
      addCredential: "Attestatie toevoegen",
      removeCredential: "Attestatie verwijderen",
      template: "Sjabloon",
      templateNone: "Geen sjabloon",
      deleteTemplate: "Sjabloon verwijderen",
      saveAsTemplate: "Opslaan als sjabloon",
      templateName: "Naam van het sjabloon",
      templateNamePlaceholder:
        "Naam van het sjabloon, bijv. Beschikking beschermingsbewind",
      saveTemplate: "Opslaan",
      send: "Verzoek versturen",
      note: "Het verzoek wordt ondertekend als {{org}} en via veilige bezorging verstuurd. De beheerder van de ontvanger beslist of er wordt gedeeld.",
      errors: {
        recipientRequired: "Vul het adres van de ontvanger in.",
        recipientInvalid: "Vul een geldig adres in.",
        vctRequired: "Vul een type attestatie in.",
        vctInvalid: "Een type attestatie mag geen spaties bevatten.",
        claimInvalid: "Een gegevensnaam mag geen spaties bevatten.",
        tooManyClaims: "Vraag maximaal 50 gegevens per attestatie.",
        templateNameRequired: "Geef het sjabloon een naam.",
        templateNameTooLong: "Gebruik maximaal 120 tekens.",
        templateNameTaken: "Er bestaat al een sjabloon met deze naam.",
      },
    },
  },
  qerds: {
    title: "Veilige bezorging",
    subtitle:
      "Juridisch bindende berichten via de gekwalificeerde dienst voor elektronische aangetekende bezorging",
    newMessage: "Nieuw bericht",
    checkInbox: "Postvak controleren",
    checking: "Controleren…",
    loadError: "Berichten laden mislukt: {{message}}",
    emptyInbox: "Nog geen berichten ontvangen.",
    emptyOutbox: "Nog geen berichten verstuurd.",
    unread_one: "{{count}} ongelezen bericht",
    unread_other: "{{count}} ongelezen berichten",
    unreadItem: "Ongelezen",
    tabs: {
      inbox: "Postvak IN",
      outbox: "Verzonden",
    },
    columns: {
      subject: "Onderwerp",
      from: "Van",
      to: "Aan",
      status: "Status",
      when: "Wanneer",
    },
    direction: {
      inbound: "Ontvangen",
      outbound: "Verzonden",
    },
    message: {
      title: "Bericht",
      notFound: "Dit bericht kon niet worden gevonden.",
      fromLine: "Van {{address}}",
      toLine: "Aan {{address}}",
      content: "Bericht",
      noBody: "Dit bericht heeft geen tekst.",
      providerRef: "Providerreferentie",
      sentAt: "Verzonden",
      deliveredAt: "Bezorgd",
    },
    offer: {
      title: "Credentialaanbod",
      status: {
        accepting: "Bezig met accepteren…",
        accepted: "Toegevoegd aan de wallet",
        declined: "Geweigerd",
        failed: "Niet meer geaccepteerd door de uitgever",
      },
      review: "Bekijk bij Attestaties",
      rawEnvelope: "Ruwe envelop",
    },
    evidence: {
      title: "Bezorgbewijs",
      description:
        "Fraudebestendig bewijs van verzending en ontvangst, elk met een gekwalificeerd tijdstempel.",
      empty: "Er is nog geen bewijs voor dit bericht vastgelegd.",
      stampedAt: "Gekwalificeerd tijdstempel: {{when}}",
      raw: "Ruw bewijs",
      types: {
        submissionAccepted: "Indiening geaccepteerd",
        submissionRejected: "Indiening geweigerd",
        relayAccepted: "Geaccepteerd door de aanbieder van de ontvanger",
        relayRejected: "Geweigerd door de aanbieder van de ontvanger",
        relayForwarded: "Doorgestuurd naar de aanbieder van de ontvanger",
        deliveryAttempted: "Wacht op de ontvanger",
        deliveryConfirmed: "Bezorgd",
        deliveryFailed: "Bezorging mislukt",
        deliveryExpired: "Bezorging verlopen",
        retrievalConfirmed: "Opgehaald door de ontvanger",
        retrievalTimeout: "Niet op tijd opgehaald",
        acceptanceConfirmed: "Geaccepteerd door de ontvanger",
        acceptanceRejected: "Geweigerd door de ontvanger",
      },
    },
    compose: {
      title: "Nieuw bericht",
      subtitle:
        "Verstuur een juridisch bindend bericht via de dienst voor aangetekende bezorging.",
      send: "Versturen",
      sending: "Versturen…",
      from: "Van",
      fromDefaultOption: "{{address}} (standaard)",
      chooseContact: "Kies uit adresboek…",
      noAddressPlaceholder: "Geen digitaal adres toegewezen",
      recipient: "Ontvanger",
      recipientPlaceholder: "ontvanger@example.eu",
      subjectLabel: "Onderwerp",
      bodyLabel: "Bericht",
      attachmentsLabel: "Bijlagen",
      addAttachment: "Bijlage toevoegen",
      removeAttachment: "{{name}} verwijderen",
      tooManyAttachments: "Je kunt maximaal {{max}} bestanden bijvoegen.",
      attachmentTooLarge: "Elke bijlage mag maximaal {{size}} zijn.",
      attachmentsTooLarge: "De bijlagen mogen samen maximaal {{size}} zijn.",
      note: "Bezorging verloopt asynchroon: zodra het bericht is geaccepteerd, komen bewijs en ontvangstbevestigingen na verloop van tijd binnen.",
      recipientRequired: "Voer een ontvangeradres in.",
      recipientInvalid: "Voer een geldig ontvangeradres in.",
      subjectRequired: "Voer een onderwerp in.",
      noSenderAddress:
        "Je organisatie heeft geen standaard digitaal adres. Wijs er eerst een toe.",
      error: "Bericht versturen mislukt: {{message}}",
    },
    attachments: {
      title: "Bijlagen",
      download: "Downloaden",
      downloadError:
        "De bijlage kon niet worden gedownload. Probeer het opnieuw.",
    },
    addresses: {
      title: "Digitaal adres",
      subtitle: "Het adres van je organisatie voor aangetekende bezorging",
      heading: "Digitaal adres",
      description:
        "Andere organisaties bereiken de jouwe op dit adres voor aangetekende bezorging. Het is je KVK-nummer zoals WE BUILD het schrijft, het enige id waaraan andere bedrijfswallets je bedrijf kennen.",
      empty: "Nog geen digitaal adres toegewezen.",
      default: "Standaard",
      loadError: "Adres laden mislukt: {{message}}",
    },
    contacts: {
      title: "Contacten",
      subtitle: "Opgeslagen ontvangers voor aangetekende bezorging",
      heading: "Contacten",
      description:
        "Een tijdelijk adresboek totdat de Europese Digitale Directory beschikbaar is: sla ontvangers op (naam + digitaal adres) om ze bij het opstellen opnieuw te gebruiken.",
      namePlaceholder: "bijv. Gemeente Utrecht",
      addressPlaceholder: "ontvanger@example.eu",
      legalNamePlaceholder: "Juridische naam (optioneel)",
      kvkPlaceholder: "KVK-nummer (optioneel)",
      euidPlaceholder: "EUID (optioneel)",
      kvkLabel: "KVK {{kvk}}",
      add: "Contact toevoegen",
      adding: "Toevoegen…",
      delete: "Verwijderen",
      empty: "Nog geen contacten opgeslagen.",
      loadError: "Contacten laden mislukt: {{message}}",
      taken: "Er bestaat al een contact met dat adres.",
      invalidEuid:
        "Dat is geen geldige EUID. Gebruik een vorm als NLNHR.12345678.",
      error: "Er is iets misgegaan: {{message}}",
    },
  },
  attestations: {
    title: "Attestaties",
    subtitle:
      "Geef verifieerbare credentials uit voor leden en externe ontvangers en beheer ze.",
    newTemplate: "Nieuw sjabloon",
    issue: "Attestatie uitgeven",
    qualified: "Gekwalificeerd",
    credentialImageAlt: "Credentialafbeelding",
    loadError: "Attestaties laden mislukt: {{message}}",
    walletActivation: {
      badge: "Actie nodig",
      title: "Activeer de wallet van je organisatie",
      body: "Credentials die aan je organisatie worden aangeboden, kunnen pas worden ontvangen als je de wallet van de organisatie activeert. Een aanbod dat eerder binnenkomt, blijft bewaard en wordt afgeleverd zodra de wallet actief is.",
      action: "Wallet activeren",
    },
    tabs: {
      templates: "Sjablonen",
      issued: "Uitgegeven",
      held: "Ontvangen",
      schemas: "Schema's",
      keys: "Sleutels",
    },
    templates: {
      empty: "Nog geen sjablonen.",
      moreAttributes: "+{{count}}",
      issuedCount_one: "{{count}} uitgegeven",
      issuedCount_other: "{{count}} uitgegeven",
      issueAction: "Uitgeven →",
      delete: "Sjabloon verwijderen",
      confirmDelete: "Sjabloon “{{name}}” verwijderen?",
    },
    issued: {
      empty: "Nog geen attestaties uitgegeven.",
      cancel: "Aanbod annuleren",
      revoke: "Intrekken",
      revokeDialog: {
        title: "Credential intrekken",
        hint: "De houder krijgt te horen dat deze credential is ingetrokken, en waarom. Intrekken kan niet ongedaan worden gemaakt.",
        reasonLabel: "Reden",
        reasonPlaceholder: "Waarom wordt hij ingetrokken? De houder leest dit.",
        confirm: "Credential intrekken",
      },
      columns: {
        recipient: "Ontvanger",
        schema: "Schema",
        status: "Status",
        issued: "Uitgegeven",
        actions: "Acties",
      },
    },
    offers: {
      title: "Wacht op je beslissing",
      description:
        "Deze credentials zijn aan je organisatie aangeboden. Accepteren zet er een in de wallet; weigeren laat hem erbuiten.",
      memberTitle: "Wacht op de beslissing van een beheerder",
      memberDescription:
        "Deze credentials zijn aan je organisatie aangeboden. Een organisatiebeheerder beslist of ze aan de wallet worden toegevoegd.",
      from: "Aangeboden door {{sender}}",
      pending: "Wacht op beslissing",
      accept: "Accepteren",
      decline: "Weigeren",
      confirmDecline:
        "“{{name}}” van {{sender}} weigeren? De credential wordt niet aan de wallet toegevoegd.",
      unnamedCredential: "Credential",
      loadError: "Kan de aanbiedingen niet laden: {{message}}",
    },
    held: {
      chip: "{{label}}  {{count}}",
      shown_one: "{{shown}} van {{count}} credential",
      shown_other: "{{shown}} van {{count}} credentials",
      noMatchHint: "Probeer een ander filter of wis de zoekopdracht.",
      credentialCount_one: "{{count}} credential",
      credentialCount_other: "{{count}} credentials",
      line: {
        revoked: "ingetrokken door de uitgever",
        expired: "verlopen {{date}}",
        expiring_zero: "verloopt vandaag",
        expiring_one: "verloopt over {{count}} dag",
        expiring_other: "verloopt over {{count}} dagen",
      },
      reason: {
        revoked: "Op de statuslijst van de uitgever",
        revokedChecked: "Ingetrokken gezien {{date}}",
        expired_zero: "Vandaag verlopen",
        expired_one: "{{count}} dag geleden verlopen",
        expired_other: "{{count}} dagen geleden verlopen",
        expiring: "Vernieuwen voor {{date}}",
      },
      banner: {
        revoked: "Ingetrokken door de uitgever",
        revokedChecked: "Ingetrokken door de uitgever, gezien {{date}}",
        revokedBody:
          "De uitgever heeft deze credential op zijn statuslijst gezet. Hij kan niet meer worden getoond: elke verificateur die de statuslijst controleert, weigert hem.",
        expired: "Verlopen op {{date}}",
        expiredBody:
          "De attributen hieronder zijn nog leesbaar, maar verificateurs weigeren hem totdat je een nieuwe van de uitgever ontvangt.",
        expiring: "Verloopt op {{date}}",
        expiringBody:
          "Vraag de uitgever voor die datum om een nieuwe om onderbreking te voorkomen.",
        valid: "Geldig tot {{date}}",
        validForever: "Geldig, verloopt niet",
        validBody:
          "De handtekening en de uitgever zijn bij ontvangst gecontroleerd, en de status wordt opnieuw gecontroleerd tegen de statuslijst van de uitgever.",
        validNoStatusBody:
          "De handtekening en de uitgever zijn bij ontvangst gecontroleerd. De uitgever publiceert er geen statuslijst voor, dus hij kan niet worden ingetrokken.",
      },
      history: {
        received: "Ontvangen",
        via: "via {{source}}",
        from: "van {{sender}}",
        acceptedBy: "geaccepteerd door {{name}}",
        revoked: "Ingetrokken door de uitgever",
        revokedDetail: "gevonden op zijn statuslijst",
        reinstated: "Weer geldig",
        reinstatedDetail:
          "de statuslijst van de uitgever markeert hem niet meer",
        checked: "Statuslijst gecontroleerd",
        checkedRevoked: "ingetrokken",
        checkedValid: "niet ingetrokken",
      },
      checks: {
        signature: "Handtekening geldig",
        issuerTrusted: "Uitgever vertrouwd",
        atReceipt: "bij ontvangst, {{date}}",
        seeded: "Demo-credential uit de seed, niet gecontroleerd",
        noStatusList: "Geen statuslijst: kan niet worden ingetrokken",
        revoked: "Ingetrokken op de statuslijst van de uitgever",
        notRevoked: "Niet op de statuslijst",
        checked: "gecontroleerd {{when}}",
        outsideValidity: "Buiten de geldigheidsperiode",
        expired: "verlopen {{date}}",
        withinValidity: "Binnen de geldigheidsperiode",
        lastChecked: "laatst gecontroleerd {{when}}",
      },
      empty: "Nog geen credentials ontvangen.",
      noMatch: "Geen credentials komen overeen met je zoekopdracht.",
      delete: "Verwijderen",
      confirmDelete: "Credential “{{name}}” verwijderen?",
      viewDetail: "Details van {{name}} bekijken",
      search: "Zoek op naam, type of uitgever…",
      reset: "Herstellen",
      fields: {
        validUntil: "Geldig tot",
        issuer: "Uitgegeven door",
        source: "Ontvangen via",
        received: "Ontvangen",
      },
      sections: {
        attention: "Vraagt aandacht",
        valid: "Geldig",
      },
      status: {
        valid: "Geldig",
        expiringSoon: "Verloopt binnenkort",
        expired: "Verlopen",
        revoked: "Ingetrokken",
      },
      filters: {
        all: "Alle",
        status: "Status",
        source: "Ontvangen via",
        allSources: "Alle bronnen",
      },
      sources: {
        qerds: "QERDS",
        openid4vci: "OpenID4VCI",
        bootstrap: "Onboarding",
      },
      detail: {
        byline:
          "Uitgegeven door {{issuer}} · ontvangen {{received}} via {{source}}",
        export: "Exporteren als JSON",
        recheck: "Status opnieuw controleren",
        attributeCount_one: "{{count}} attribuut",
        attributeCount_other: "{{count}} attributen",
        attributesNote:
          "Attributen worden alleen op je eigen wallet-infrastructuur opgeslagen. Elke vrijgave wordt vastgelegd in het auditlog.",
        history: "Geschiedenis",
        provenance: "Herkomst",
        checks: "Controles",
        issuerEndpoint: "Endpoint van de uitgever",
        format: "Formaat",
        receivedVia: "{{date}} · via {{source}}",
        validity: "Geldigheid",
        validityRevoked: "{{validity}}, ingetrokken",
        heldBy: "In bezit van",
        heldByValue: "Business wallet van {{org}}",
        title: "Credential",
        notFound: "Deze credential zit niet in de wallet.",
        type: "Type credential",
        attributes: "Attributen",
        noAttributes: "Deze credential geeft geen attributen vrij.",
        doesNotExpire: "Verloopt niet",
        rulebookMatch: "Voldoet aan het WE BUILD-rulebook {{rulebook}}.",
        rulebookMismatch:
          "Voldoet niet aan het WE BUILD-rulebook {{rulebook}}. Andere WE BUILD-wallets kunnen hem weigeren.",
      },
    },
    schemas: {
      empty: "Nog geen schema's.",
      newAction: "Nieuw schema",
      delete: "Schema verwijderen",
      confirmDelete: "Schema “{{name}}” verwijderen?",
    },
    rulebooks: {
      openAction: "Importeren uit WE BUILD",
      title: "Een WE BUILD-rulebook importeren",
      intro:
        "Een rulebook-schema volgt het WE BUILD-attestatierulebook precies. Type en attributen liggen vast, en elke uitgegeven credential wordt tegen het rulebook gecontroleerd.",
      import: "Importeren",
      imported: "Geïmporteerd",
      importError: "Het rulebook importeren mislukt: {{message}}",
      aboutOrganization: "Over een organisatie",
      aboutPerson: "Over een persoon",
      attributeCount_one: "{{count}} attribuut",
      attributeCount_other: "{{count}} attributen",
      tag: "WE BUILD",
    },
    keys: {
      empty: "Nog geen sleutels.",
      add: "Sleutel toevoegen",
      suspend: "Opschorten",
      revoke: "Intrekken",
      labelLabel: "Label",
      labelPlaceholder: "bijv. Standaard ondertekeningssleutel",
      kindLabel: "Soort",
      providerRef: "Providerreferentie",
      error: "De sleutel toevoegen mislukt: {{message}}",
      kinds: {
        walletManaged: "Wallet-beheerd",
        qualifiedCertificate: "Gekwalificeerd certificaat",
      },
    },
    schemaForm: {
      createTitle: "Nieuw schema",
      editTitle: "Schema bewerken",
      create: "Schema aanmaken",
      save: "Wijzigingen opslaan",
      vct: "Verifieerbaar credentialtype (VCT)",
      vctPlaceholder: "bijv. https://example.com/vct/employee",
      vctRequired: "Voer een VCT in.",
      displayName: "Weergavenaam",
      displayNameRequired: "Voer een weergavenaam in.",
      displayNames: "Weergavenamen per taal",
      image: "Credentialafbeelding",
      imageChoose: "Bestand kiezen",
      imageRemove: "Verwijderen",
      imageHint:
        "Wordt getoond op de credentialkaart in de wallet. PNG, JPEG, GIF, WebP of SVG, tot 512 KB.",
      imageTypeInvalid:
        "De afbeelding moet een PNG-, JPEG-, GIF-, WebP- of SVG-afbeelding zijn.",
      imageTooLarge: "De afbeelding mag maximaal 512 KB zijn.",
      imagePreviewAlt: "Voorbeeld van credentialafbeelding",
      credentialConfigId: "Credentialconfiguratie-ID",
      credentialConfigRequired: "Voer een credentialconfiguratie-ID in.",
      translationLang: "Taal",
      translationLangPlaceholder: "bijv. en",
      addTranslation: "Vertaling toevoegen",
      removeTranslation: "Vertaling verwijderen",
      subjectType: "Subjecttype",
      subjectNaturalPerson: "Natuurlijk persoon",
      subjectOrganization: "Organisatie",
      status: "Status",
      qualified: "Gekwalificeerd credential",
      attributes: "Attributen",
      rulebookFixed:
        "WE BUILD legt de attributen en het onderwerp van dit schema vast. Die zijn hier niet te wijzigen.",
      addAttribute: "Attribuut toevoegen",
      attributesRequired: "Voeg minstens één attribuut toe.",
      attrKey: "Sleutel",
      attrLabel: "Label",
      attrType: "Type",
      attrRequired: "Verplicht",
      attrTranslations: "Labels per taal",
      types: {
        string: "Tekst",
        integer: "Geheel getal",
        number: "Getal",
        boolean: "Booleaans",
        date: "Datum",
      },
      removeAttribute: "Attribuut verwijderen",
      error: "Het schema opslaan mislukt: {{message}}",
      issuerConfig: "Uitgeverconfiguratie (vertalingen)",
      issuerConfigShow: "Uitgeverconfiguratie tonen",
      issuerConfigHide: "Uitgeverconfiguratie verbergen",
      issuerConfigHint:
        "De uitgever leest deze vertalingen niet tijdens runtime. Commit de onderstaande fragmenten naar de configuratie-repo van de uitgever (openid4vc-poc-ops) en deploy opnieuw zodat wallets het credential en zijn claims in elke taal tonen.",
      issuerConfigMetadata:
        "Metadatafragment — voeg samen in credential_configurations_supported in conf/metadata/<instance>.json",
      issuerConfigVct: "VCT-document — voeg toe als conf/vct/<name>.json",
      issuerConfigImage: "Credentialafbeelding ingesloten in de configuratie:",
      issuerConfigError: "De uitgeverconfiguratie kon niet worden geladen.",
    },
    templateForm: {
      createTitle: "Nieuw sjabloon",
      editTitle: "Sjabloon bewerken",
      create: "Sjabloon aanmaken",
      save: "Wijzigingen opslaan",
      name: "Naam",
      nameRequired: "Voer een naam in.",
      schema: "Schema",
      schemaRequired: "Kies een schema.",
      selectSchema: "Selecteer een schema…",
      validitySeconds: "Geldigheid (seconden)",
      key: "Ondertekeningssleutel",
      noKey: "Geen sleutel (standaard)",
      status: "Status",
      defaultAttributes: "Standaard attribuutwaarden",
      copyFrom: "{{attribute}} overnemen van onderwerp",
      noSource: "Niet overnemen — voer een vaste waarde in",
      sourcePrefill: "Bij uitgifte overgenomen van de ontvanger",
      error: "Het sjabloon opslaan mislukt: {{message}}",
      statusListRequired:
        "Een geldigheid van meer dan 24 uur vereist een statuslijst om de credential op in te trekken, en die heeft deze omgeving niet. Vul 86400 seconden of minder in.",
      rulebookStatusListRequired:
        "Rulebook-credentials krijgen hun geldigheid van de rulebook-uitgever, en die heeft in deze omgeving geen statuslijst om ze op in te trekken. Rulebook-sjablonen kunnen pas worden opgeslagen als die er is.",
    },
    sources: {
      givenNames: "Ontvanger · voornaam",
      lastName: "Ontvanger · achternaam",
      fullName: "Ontvanger · volledige naam",
      preferredName: "Ontvanger · roepnaam",
      email: "Ontvanger · e-mail",
      phone: "Ontvanger · telefoon",
      role: "Ontvanger · rol",
      jobTitle: "Ontvanger · functie",
      department: "Ontvanger · afdeling",
      orgName: "Organisatie · juridische naam",
      orgKvkNumber: "Organisatie · KVK-nummer",
      orgEuid: "Organisatie · EUID",
      orgDigitalAddress: "Organisatie · digitaal adres",
    },
    rulebookForm: {
      showOptional: "Optionele velden tonen",
      hideOptional: "Optionele velden verbergen",
      options: {
        AMLOfficerDeclaration: "Verklaring van de Wwft-functionaris",
        ANNULLED: "Nietig verklaard",
        ATECO: "ATECO",
        ArticlesOfAssociation: "Statuten",
        CAE: "CAE",
        CAEN: "CAEN",
        CANCELLED: "Ingetrokken",
        CNAE: "CNAE",
        "CZ-NACE": "CZ-NACE",
        CommercialRegister: "Handelsregister",
        DB07: "DB07",
        DRIVING_LICENSE: "Rijbewijs",
        DUPLICATE: "Dubbel",
        EAA: "Elektronische attestatie van attributen (EAA)",
        GovernanceChart: "Organogram",
        ISSUED: "Uitgegeven",
        KAD: "KAD",
        LAPSED: "Verlopen",
        NACE: "NACE",
        "NACE-BEL": "NACE-BEL",
        NAF: "NAF",
        NATIONAL_ID: "Identiteitskaart",
        NKD: "NKD",
        NOGA: "NOGA",
        NotarialDeed: "Notariële akte",
        OKEC: "OKEC",
        ONACE: "ONACE",
        OTHER: "Anders",
        Other: "Anders",
        PASSPORT: "Paspoort",
        PENDING_ARCHIVAL: "Wacht op archivering",
        PENDING_TRANSFER: "Wacht op overdracht",
        PENDING_VALIDATION: "Wacht op validatie",
        PKD: "PKD",
        "PUB-EAA":
          "Attestatie van een overheidsorgaan dat verantwoordelijk is voor een authentieke bron (PuB-EAA)",
        "PuB-EAA":
          "Attestatie van een overheidsorgaan dat verantwoordelijk is voor een authentieke bron (PuB-EAA)",
        QEAA: "Gekwalificeerde elektronische attestatie van attributen (QEAA)",
        RESIDENCE_PERMIT: "Verblijfsvergunning",
        RETIRED: "Buiten gebruik",
        SBI: "SBI",
        SKD: "SKD",
        SNI: "SNI",
        ShareRegister: "Aandeelhoudersregister",
        ShareholderAgreement: "Aandeelhoudersovereenkomst",
        TEAOR: "TEAOR",
        TOL: "TOL",
        TRANSFERRED: "Overgedragen",
        TransparencyRegister: "UBO-register",
        TrustDeed: "Trustakte",
        "UK SIC": "UK SIC",
        WZ: "WZ",
        active: "Actief",
        alone: "Zelfstandig",
        arrangement_beneficiary: "Begunstigde van een trust",
        arrangement_default_taker: "Begunstigde bij gebreke van een keuze",
        arrangement_object_of_power: "Begunstigde krachtens een bevoegdheid",
        arrangement_other_control: "Andere zeggenschap over de constructie",
        arrangement_protector: "Protector van een trust",
        arrangement_settlor: "Oprichter van een trust",
        arrangement_trustee: "Trustee",
        control_acting_in_concert: "In onderling overleg handelen",
        control_contractual: "Zeggenschap via een overeenkomst",
        control_family_relationships: "Zeggenschap via familiebanden",
        control_management: "Zeggenschap via het bestuur",
        control_nominee: "Via een stroman",
        control_other_means: "Zeggenschap op andere wijze",
        control_veto: "Vetorecht",
        control_voting_25_plus: "Meer dan 25% van de stemrechten",
        control_voting_direct: "Directe stemrechten",
        control_voting_indirect: "Indirecte stemrechten",
        inactive: "Niet actief",
        joint: "Gezamenlijk",
        ownership_25_plus: "Bezit meer dan 25%",
        ownership_direct: "Direct eigendom",
        ownership_indirect: "Indirect eigendom",
      },
      intro:
        "Dit sjabloon volgt een WE BUILD-rulebook. Vul de claims in; ze worden tijdens het typen en bij het uitgeven tegen het rulebook gecontroleerd. De voorbeelden zijn alleen een hulp.",
      issuerHint: "Ingevuld vanuit je organisatie.",
      variant: "Soort",
      addRow: "{{label}} toevoegen",
      removeRow: "Verwijderen",
      row: "{{label}} {{index}}",
      choose: "Kies…",
      yes: "Ja",
      invalid: "Niet alle velden zijn goed ingevuld.",
      errors: {
        required: "Dit veld is verplicht.",
        pattern: "Deze waarde heeft niet de juiste vorm.",
        enum: "Kies een van de opties.",
        email: "Vul een geldig e-mailadres in.",
        uri: "Vul een volledige URL in, zoals https://example.com.",
        number: "Vul een getal in.",
        integer: "Vul een geheel getal in.",
        minimum: "De waarde is te laag.",
        maximum: "De waarde is te hoog.",
        minLength: "Deze waarde is te kort.",
        minItems: "Voeg er minstens één toe.",
      },
      claims: {
        address: "Adres",
        admin_unit_l1: "Regio",
        admin_unit_l2: "Subregio",
        admin_unit_level_1: "Land (bestuurlijke eenheid)",
        admin_unit_level_2: "Regio",
        administrative_unit: "Administratieve eenheid",
        amount: "Bedrag",
        attestation_legal_category: "Juridische categorie van de attestatie",
        authentic_source_country: "Land van de authentieke bron",
        authentic_source_id: "ID van de authentieke bron",
        authentic_source_name: "Naam van de authentieke bron",
        birth_date: "Geboortedatum",
        birth_place: "Geboorteplaats",
        care_of: "Ter attentie van",
        citizenship: "Nationaliteit (landcode)",
        code: "Code",
        contact_address: "Contactadres",
        control_details: "Toelichting op zeggenschap",
        country: "Land (code)",
        currency: "Valuta",
        data: "Gegevens (base64)",
        date_of_birth: "Geboortedatum",
        description: "Omschrijving",
        digital_contact_point: "Digitaal contactpunt",
        document_number: "Documentnummer",
        document_type: "Documentsoort",
        economic_activity: "Economische activiteit",
        economic_operator: "Ondernemer",
        effective_date: "Ingangsdatum",
        email: "E-mail",
        end_date: "Einddatum",
        expiry_date: "Vervaldatum",
        family_name: "Achternaam",
        first_name: "Voornaam",
        full_address: "Volledig adres",
        full_name: "Volledige naam",
        given_name: "Voornaam",
        house_number: "Huisnummer",
        id: "ID",
        identifier_issuing_authority: "Uitgevende instantie van het nummer",
        identifier_unique: "Uniek nummer",
        issuer: "Uitgever",
        issuing_authority: "Uitgevende instantie",
        issuing_authority_id: "ID van de uitgevende instantie",
        issuing_country: "Land van uitgifte",
        issuing_jurisdiction: "Jurisdictie van uitgifte",
        jurisdiction: "Jurisdictie",
        justification: "Grondslag",
        language: "Taal",
        legal_form_type: "Rechtsvorm",
        legal_identifier: "Juridisch nummer",
        legal_name: "Statutaire naam",
        legal_person: "Rechtspersoon",
        legal_person_activity: "Hoofdactiviteit",
        legal_person_duration: "Looptijd van de onderneming",
        legal_person_id: "EUID",
        legal_person_name: "Statutaire naam",
        legal_person_status: "Status van de onderneming",
        legal_representative: "Wettelijk vertegenwoordiger",
        lei: "LEI",
        lei_renewal_date: "Verlengdatum LEI",
        lei_status: "LEI-status",
        locality: "Plaats",
        location_designator: "Huisnummer of eenheid",
        location_status: "Status-URL",
        locator_designator: "Huisnummer of eenheid",
        locator_name: "Gebouwnaam",
        name: "Naam",
        nationality: "Nationaliteit",
        natural_person: "Natuurlijk persoon",
        nomenclature: "Classificatie",
        nomenclature_version: "Versie van de classificatie",
        organisation_type: "Rechtsvorm",
        ownership_percentage: "Eigendom (%)",
        person: "Persoon",
        person_identifier: "Identiteitsbewijs",
        person_unique_identifier: "Uniek persoonsnummer",
        personal_administrative_number: "Persoonlijk administratienummer",
        po_box: "Postbus",
        post_code: "Postcode",
        post_name: "Plaats",
        post_office_box: "Postbus",
        postal_code: "Postcode",
        region: "Regio",
        registered_address: "Statutair adres",
        registered_eu_cross_border_transactions:
          "Geregistreerd voor grensoverschrijdende EU-transacties",
        registration_date: "Registratiedatum",
        registration_member_state: "Lidstaat van registratie",
        residential_address: "Woonadres",
        share_capital: "Geplaatst kapitaal",
        signatory_rule: "Vertegenwoordigingsbevoegdheid",
        source: "Bron",
        start_date: "Begindatum",
        street: "Straat",
        surname: "Achternaam",
        thorough_fare: "Straat",
        thoroughfare: "Straat",
        threshold_met: "Behaalde drempel",
        tin: "Fiscaal nummer",
        type: "Soort",
        ubo: "Uiteindelijk belanghebbende",
        url: "URL",
        validity_period: "Geldigheidsperiode",
        value: "Waarde",
        vat_id: "Btw-id",
        vat_id_authentic_source: "Authentieke bron btw",
        voting_rights_percentage: "Stemrechten (%)",
        website: "Website",
      },
    },
    wizard: {
      title: "Attestatie uitgeven",
      offerTitle: "Attestatie aangeboden",
      next: "Volgende",
      back: "Terug",
      submit: "Attestatie uitgeven",
      steps: {
        template: "Sjabloon",
        recipient: "Ontvanger",
        attributes: "Attributen",
      },
      noTemplates: "Geen sjablonen beschikbaar. Maak eerst een sjabloon aan.",
      recipientMember: "Lid",
      recipientExternal: "Extern",
      selectMember: "Selecteer een lid…",
      externalEmail: "E-mailadres ontvanger",
      externalPlaceholder: "ontvanger@example.com",
      deliveryMethod: "Bezorging",
      deliveryQr: "QR-code tonen",
      deliveryEmail: "Per e-mail versturen",
      selectContact: "Selecteer een organisatie…",
      noContacts: "Nog geen organisaties in je adresboek.",
      manageContacts: "Een contact toevoegen",
      recipientRequired: "Kies een ontvanger.",
      noAttributes: "Dit sjabloon heeft geen attributen om in te vullen.",
      attributeRequired: "Dit attribuut is verplicht.",
      identifierTitle: "Identificatie (WE BUILD)",
      identifierHint:
        "WE BUILD vereist minstens één identificatie van de organisatie. De EUID komt uit het adresboek.",
      identifierRequired: "Vul minstens één identificatie in.",
      identifierFields: {
        euid: "EUID",
        lei: "LEI",
        tax: "Fiscaal nummer",
        other: "Andere identificatie",
      },
      reviewTemplate: "Sjabloon",
      reviewRecipient: "Ontvanger",
      offerHint:
        "Scan de QR-code met de wallet van de ontvanger om de attestatie te claimen.",
      offerEmailedHint:
        "Er is een claimlink gemaild naar {{recipient}}. Ze kunnen deze QR-code ook scannen om nu te claimen.",
      offerSentTitle: "Offer verstuurd",
      offerOrgHint:
        "De offer is via QERDS aan de organisatie bezorgd. Een beheerder daar moet deze accepteren via het Wallet-tabblad voordat de offer in de wallet van de organisatie terechtkomt.",
      openWallet: "Open wallet",
      txCode: "Transactiecode: {{code}}",
      waiting: "Wachten tot de ontvanger claimt…",
      claimedTitle: "Attestatie geclaimd",
      claimedHint:
        "De ontvanger heeft de attestatie aan zijn wallet toegevoegd.",
      done: "Klaar",
      error: "De attestatie uitgeven mislukt: {{message}}",
      unknownAttribute:
        "Een van de attributen hoort niet bij het schema van dit sjabloon.",
      missingAttribute: "Een verplicht attribuut ontbreekt.",
      invalidClaims: "De claims voldoen niet aan het rulebook. {{message}}",
      statusListRequired:
        "De geldigheid van dit sjabloon is meer dan 24 uur. Dat vereist een statuslijst om de credential op in te trekken, en die heeft deze omgeving niet. Zet de geldigheid van het sjabloon op 24 uur of minder.",
      rulebookStatusListRequired:
        "De rulebook-uitgever heeft in deze omgeving geen statuslijst om deze credential op in te trekken, dus rulebook-credentials kunnen pas worden uitgegeven als die er is.",
      mandateRequired:
        'Een EU-volmacht rust op een mandaat. Geef hem uit vanaf het mandaat onder Instellingen › Mandaten, met "Uitgeven als EU-volmacht".',
    },
  },
  postguard: {
    title: "PostGuard-bestanden",
    subtitle:
      "End-to-end versleutelde bestandsoverdracht naar e-mailadressen van ontvangers",
    loadError: "Verzonden bestanden laden mislukt: {{message}}",
    empty: "Nog geen bestanden verstuurd.",
    fileMeta: "{{size}} · versleuteld met PostGuard",
    columns: {
      file: "Bestand",
      recipient: "Ontvanger",
      sent: "Verzonden",
      state: "Status",
    },
    state: {
      sent: "Verzonden",
    },
    about: {
      title: "Over PostGuard",
      tagline: "Identiteitsgebaseerde versleuteling",
      body: "Bestanden worden zo versleuteld dat alleen een ontvanger die eigendom van het opgegeven e-mailadres kan bewijzen ze kan openen. Geen account, geen gedeeld geheim.",
    },
    notReady: {
      title: "PostGuard moet worden geconfigureerd",
      adminBody:
        "Stel de versleutelingssleutel en de API-sleutel in het configuratiepaneel in voordat deze organisatie versleutelde bestanden kan versturen.",
      memberBody:
        "Vraag een organisatiebeheerder om PostGuard te configureren voordat deze organisatie versleutelde bestanden kan versturen.",
      deploymentTitle: "PostGuard is niet beschikbaar",
      deploymentBody:
        "PostGuard is niet geconfigureerd op deze deployment. Neem contact op met je platformbeheerder.",
    },
    encryptionKey: {
      title: "Versleutelingssleutel",
      subtitle: "Beschermt de API-sleutel van deze organisatie in rust",
      help: "Stel een versleutelingssleutel in voor deze organisatie. Voer een sterk geheim in of genereer er een; het wordt opgeslagen, verpakt door de deploymentsleutel, nooit in leesbare vorm.",
      rotateHelp:
        "Stel een nieuwe versleutelingssleutel in. De opgeslagen API-sleutel wordt automatisch opnieuw versleuteld.",
      placeholder: "Voer een sleutel in of genereer er een",
      generate: "Een sterke sleutel genereren",
      rotate: "Roteren",
      remove: "Verwijderen",
      set: "Versleutelingssleutel geconfigureerd",
      setOn: "Versleutelingssleutel ingesteld {{when}}",
      invalid: "De versleutelingssleutel mag niet leeg zijn.",
      error: "De versleutelingssleutel opslaan mislukt: {{message}}",
      notConfiguredMember:
        "Nog geen versleutelingssleutel geconfigureerd. Vraag een organisatiebeheerder om er een in te stellen.",
    },
    apiKey: {
      title: "Zakelijke API-sleutel",
      subtitle: "Wordt gebruikt om namens deze organisatie te versturen",
      help: "Plak je API-sleutel van PostGuard for Business. Deze wordt versleuteld opgeslagen en nooit blootgesteld aan de browser.",
      replace: "Vervangen",
      remove: "Verwijderen",
      invalid: "Dat is geen geldige API-sleutel van PostGuard for Business.",
      error: "De API-sleutel opslaan mislukt: {{message}}",
      readyMember: "PostGuard is klaar voor gebruik.",
      needsEncryptionKey:
        "Stel hierboven een versleutelingssleutel in voordat je je API-sleutel toevoegt.",
      notConfiguredMember:
        "Nog geen API-sleutel geconfigureerd. Vraag een organisatiebeheerder om er een toe te voegen.",
    },
    notifications: {
      title: "Notificaties voor ontvangers",
      subtitle:
        "Wie de e-mail verstuurt die ontvangers laat weten dat er een bestand klaarstaat",
      postguardTitle: "PostGuard-mailservice",
      postguardBody:
        "PostGuard stelt ontvangers op de hoogte. Het afzenderadres komt uit het PostGuard for Business-account van deze organisatie.",
      smtpTitle: "Eigen SMTP-server",
      smtpBody:
        "De eigen SMTP-server van deze organisatie verstuurt de notificatie, met een link naar het versleutelde bestand.",
      smtpHint:
        "Configureer en schakel de SMTP-server van deze organisatie in op het tabblad E-mail. Zonder dat meldt het versturen van een bestand dat SMTP niet is geconfigureerd.",
      member: "Notificaties voor ontvangers worden verzonden via: {{method}}.",
      error: "Kon de notificatie-instellingen niet opslaan: {{message}}",
    },
    send: {
      action: "Versleuteld bestand versturen",
      title: "Versleuteld bestand versturen",
      subtitle:
        "Versleutel een of meer bestanden naar e-mailadressen van ontvangers.",
      submit: "Versleutelen & versturen",
      sending: "Versleutelen…",
      fileLabel: "Bestand",
      fileCta: "Kies een bestand, of klik om te bladeren",
      fileHint: "Tot 100 MB",
      fileRequired: "Selecteer minstens één bestand.",
      recipientsLabel: "E-mailadressen van ontvangers",
      recipientPlaceholder: "finance@example.com",
      addRecipient: "Nog een ontvanger toevoegen",
      removeRecipient: "Ontvanger verwijderen",
      recipientsInvalid: "Voer minstens één geldig e-mailadres in.",
      expiryLabel: "Verloopt na",
      expiry: {
        "7d": "7 dagen",
        "30d": "30 dagen",
        never: "Nooit",
      },
      messageLabel: "Bericht (optioneel)",
      notify: "Ontvangers per e-mail op de hoogte stellen",
      note: "Ontvangers krijgen een link en ontgrendelen de bestanden door eigendom van hun e-mailadres te bewijzen.",
      noApiKey:
        "Configureer eerst een PostGuard API-sleutel voor deze organisatie.",
      notConfigured: "PostGuard is niet geconfigureerd op deze deployment.",
      tooLarge: "De upload is te groot (max. 100 MB).",
      upstream:
        "PostGuard kon het verzoek niet verwerken. Probeer het opnieuw.",
      error: "Het bestand versturen mislukt: {{message}}",
    },
  },
};
