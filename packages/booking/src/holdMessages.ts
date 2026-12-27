/**
 * The copy of a held slot after things go wrong: the cap on slots held at
 * once, the cooldown on hours just held without paying, and the failure page's
 * way back to a booking whose payment was rejected. Spread into `BOOKING_MESSAGES.publicBooking`.
 */
export const HOLD_MESSAGES = {
  holdCooldown: 'Este horario se reservó hace poco desde esta conexión sin completar el pago. Probar en unos minutos o elegir otro horario.',
  holdCap: 'Ya hay 3 horarios reservándose desde esta conexión. Terminar o soltar uno para elegir otro.',
  paymentFailedHeldDescription:
    'No se cobró nada. El turno sigue guardado unos minutos: se puede reintentar el pago o liberarlo y elegir otro horario.',
  paymentFailedRetry: 'Reintentar el pago',
  paymentFailedRetryGone: 'Esta reserva ya no se puede pagar. Elegir un horario de nuevo.',
  paymentFailedActionError: 'No se pudo completar la acción. Intentar de nuevo.',
  paymentFailedInProcess: 'Mercado Pago todavía está procesando el pago. Esperar unos minutos antes de volver a intentar.',
  paymentFailedBackToComplex: 'Volver al complejo',
} as const;
