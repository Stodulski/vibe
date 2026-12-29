package mailer

import (
	"context"
	"fmt"
	"html"
)

// The security notices of an account. Each one reports something that already
// happened, so none carries a link that acts on the account: a reply reaches
// support, and the reset page is linked by its plain address. They have no
// opt-out.

// SendPasswordChanged tells an account its password was just changed.
func (m *Mailer) SendPasswordChanged(ctx context.Context, to, firstName string) error {
	const subject = "Se cambió la contraseña - Vibe"
	forgot := m.appURL + "/forgot-password"

	content := title("La contraseña se cambió.") +
		p(greeting(firstName)+" La contraseña de tu cuenta de Vibe se cambió recién. Ya se puede entrar con la nueva.", 16, 16) +
		button(m.appURL+"/login", "Iniciar sesión") +
		muted(fmt.Sprintf("Si no reconocés este cambio, %s y respondé este email para que te ayudemos.", link(forgot, "pedí una contraseña nueva")))

	return m.sendWith(ctx, to, subject, m.wrap("Se cambió la contraseña", "La contraseña de tu cuenta de Vibe se cambió.", content),
		outbound{replyTo: supportEmail})
}

// SendEmailChanged tells the account's PREVIOUS address that the account now
// answers at newEmail.
func (m *Mailer) SendEmailChanged(ctx context.Context, to, firstName, newEmail string) error {
	const subject = "Se cambió el email de la cuenta - Vibe"

	content := title("El email de la cuenta se cambió.") +
		p(fmt.Sprintf("%s Desde ahora tu cuenta de Vibe usa <strong>%s</strong>. A esta dirección no te vamos a escribir más.",
			greeting(firstName), html.EscapeString(newEmail)), 16, 16) +
		button("mailto:"+supportEmail, "Escribirnos") +
		muted("Si no reconocés este cambio, respondé este email y te ayudamos a recuperar la cuenta.")

	return m.sendWith(ctx, to, subject, m.wrap("Se cambió el email de la cuenta", "Tu cuenta de Vibe ahora usa otro email.", content),
		outbound{replyTo: supportEmail})
}

// SendAccountDeleted confirms an account was deleted.
func (m *Mailer) SendAccountDeleted(ctx context.Context, to, firstName string) error {
	const subject = "Se eliminó tu cuenta - Vibe"

	content := title("Tu cuenta se eliminó.") +
		p(greeting(firstName)+" Tu cuenta de Vibe y los datos de tu complejo se eliminaron.", 16, 16) +
		p("Gracias por haber usado Vibe. Para volver, se puede crear una cuenta nueva en cualquier momento.", 16, 16) +
		button(m.publicURL, "Ir a Vibe") +
		muted("Si no reconocés este cambio, respondé este email y lo vemos juntos.")

	return m.sendWith(ctx, to, subject, m.wrap("Se eliminó tu cuenta", "Tu cuenta de Vibe se eliminó.", content),
		outbound{replyTo: supportEmail})
}

// The owner's notices about a complex's connections. Their buttons open the
// panel page that manages the connection.

// SendOwnerMPConnected tells the owner the complex can take payments online.
func (m *Mailer) SendOwnerMPConnected(ctx context.Context, to, complexName string) error {
	subject := fmt.Sprintf("MercadoPago quedó conectado - %s", complexName)
	complexEsc := html.EscapeString(complexName)

	content := title("MercadoPago quedó conectado.") +
		p(fmt.Sprintf("<strong>%s</strong> ya cobra señas online con tu cuenta de MercadoPago.", complexEsc), 16, 16) +
		button(m.appURL+"/settings?tab=billing", "Ver en el panel") +
		muted("Si no reconocés este cambio, respondé este email y te ayudamos.")

	return m.sendWith(ctx, to, subject, m.wrap("MercadoPago quedó conectado", fmt.Sprintf("%s ya cobra señas online.", complexEsc), content),
		outbound{replyTo: supportEmail})
}

// SendOwnerMPDisconnected tells the owner the complex stopped taking payments
// online.
func (m *Mailer) SendOwnerMPDisconnected(ctx context.Context, to, complexName string) error {
	subject := fmt.Sprintf("MercadoPago quedó desconectado - %s", complexName)
	complexEsc := html.EscapeString(complexName)

	content := title("MercadoPago quedó desconectado.") +
		p(fmt.Sprintf("<strong>%s</strong> dejó de cobrar señas online. Las reservas siguen entrando y se cobran en el complejo.", complexEsc), 16, 16) +
		p("Para volver a cobrar online, se puede conectar de nuevo desde el panel.", 16, 16) +
		button(m.appURL+"/settings?tab=billing", "Conectar MercadoPago") +
		muted("Si no reconocés este cambio, respondé este email y te ayudamos.")

	return m.sendWith(ctx, to, subject, m.wrap("MercadoPago quedó desconectado", fmt.Sprintf("%s dejó de cobrar señas online.", complexEsc), content),
		outbound{replyTo: supportEmail})
}

// SendOwnerMPRefreshFailed tells the owner MercadoPago stopped renewing the
// connection, so online payments stop, now or once the current access expires,
// until they reconnect.
func (m *Mailer) SendOwnerMPRefreshFailed(ctx context.Context, to, complexName string) error {
	subject := fmt.Sprintf("Volver a conectar MercadoPago - %s", complexName)
	complexEsc := html.EscapeString(complexName)

	content := title("Volver a conectar MercadoPago.") +
		p(fmt.Sprintf("MercadoPago no renovó la conexión de <strong>%s</strong> con Vibe. Sin una conexión nueva, se dejan de cobrar señas online.", complexEsc), 16, 16) +
		p("Se arregla en un minuto: hay que entrar al panel y conectar MercadoPago de nuevo.", 16, 16) +
		button(m.appURL+"/settings?tab=billing", "Conectar MercadoPago") +
		muted("Si te trabás, respondé este email y te ayudamos.")

	return m.sendWith(ctx, to, subject, m.wrap("Volver a conectar MercadoPago", "Para seguir cobrando señas online, hay que conectar MercadoPago de nuevo.", content),
		outbound{replyTo: supportEmail})
}

// SendOwnerInstagramReconnect tells the owner the complex's Instagram account
// stopped accepting Vibe, so stories pause until they reconnect.
func (m *Mailer) SendOwnerInstagramReconnect(ctx context.Context, to, complexName string) error {
	subject := fmt.Sprintf("Volver a conectar Instagram - %s", complexName)
	complexEsc := html.EscapeString(complexName)

	content := title("Volver a conectar Instagram.") +
		p(fmt.Sprintf("Instagram dejó de aceptar la conexión de <strong>%s</strong> con Vibe, así que pausamos las historias automáticas.", complexEsc), 16, 16) +
		p("Se arregla en un minuto: hay que entrar al panel y conectar Instagram de nuevo.", 16, 16) +
		button(m.appURL+"/settings?tab=instagram", "Conectar Instagram") +
		muted("Si te trabás, respondé este email y te ayudamos.")

	return m.sendWith(ctx, to, subject, m.wrap("Volver a conectar Instagram", "Para seguir publicando historias, hay que conectar Instagram de nuevo.", content),
		outbound{replyTo: supportEmail})
}
