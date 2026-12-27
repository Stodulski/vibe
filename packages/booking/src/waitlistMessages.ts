/** The copy of the "Avisarme" waitlist. Part of `BOOKING_MESSAGES.waitlist`. */
export const WAITLIST_MESSAGES = {
  notifyMe: 'Avisarme',
  full: 'Completo',
  title: 'Te avisamos cuando se libere',
  openPlayDescription: 'Con tu email, te escribimos apenas se libere un lugar.',
  tournamentDescription: 'Con tu email, te escribimos apenas se libere el lugar de una pareja.',
  /** Followed by the hour and a period: "Te escribimos apenas se libere una cancha a las 19:00." */
  slotAnyCourtPrefix: 'Te escribimos apenas se libere una cancha a las',
  emailLabel: 'Email',
  emailInvalid: 'El email no es válido',
  send: 'Enviar',
  sendSlot: 'Avisarme cuando se libere',
  sending: 'Enviando...',
  close: 'Cerrar',
  cancel: 'Cancelar',
  done: 'Listo, te avisamos por email apenas se libere. El primero que paga se queda con el lugar.',
  error: 'No se pudo guardar el email. Intentar de nuevo.',
  placeFree: 'Ya hay lugar libre para inscribirse o reservar ahora.',
  slotGone: 'Ese horario ya no se puede esperar. Elegir otro.',
  capReached: 'Ya hay muchos lugares en espera en este complejo.',
  tooMany: 'Intentar de nuevo en un rato.',
  takenFirst: 'Alguien reservó ese turno antes. Si se vuelve a liberar, te avisamos de nuevo por email.',
} as const;
