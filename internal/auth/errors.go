package auth

import "errors"

// Fehler, deren Meldung direkt an den Nutzer geht. Groß am Anfang, weil die
// Meldung im Formular angezeigt wird – ST1005 (kleine Fehlertexte) gilt für
// technische Fehler, nicht für deutsche Nutzer-Texte.
var (
	ErrInvalidCredentials = errors.New("E-Mail oder Passwort stimmt nicht")                        //nolint:staticcheck
	ErrNoSession          = errors.New("Sitzung abgelaufen oder ungültig")                         //nolint:staticcheck
	ErrRegistrationClosed = errors.New("Registrierung ist geschlossen, es gibt bereits ein Konto") //nolint:staticcheck
	ErrPasswordLength     = errors.New("Das Passwort braucht 12 bis 128 Zeichen")                  //nolint:staticcheck
)

// Interne Fehler, die nicht an den Nutzer gehen.
var (
	ErrUserNotFound     = errors.New("auth: Benutzer nicht gefunden")
	ErrPasswordMismatch = errors.New("auth: Passwort passt nicht zum Hash")
	ErrInvalidHash      = errors.New("auth: Hash ist nicht im PHC-Format")
)
