export const mp = {
  connect: 'Conectar Mercado Pago',
  reconnect: 'Volver a conectar Mercado Pago',
  disconnect: 'Desconectar',
  connected: 'Mercado Pago conectado',
  notConnected: 'Mercado Pago no conectado',
  connectDescription: 'Conectar la cuenta para recibir pagos de reservas directamente',
  reconnectRequired: 'Se perdió la conexión con Mercado Pago',
  reconnectRequiredDescription:
    'Los pagos online están pausados. Volver a conectar la cuenta para seguir recibiendo pagos de reservas.',
  renewalRefused: 'Mercado Pago no renovó la conexión',
  renewalRefusedDescription:
    'Los pagos online siguen funcionando por ahora. Volver a conectar la cuenta para que no se corten.',
  connecting: 'Conectando...',
  disconnectConfirm: '¿Desconectar Mercado Pago?',
  disconnectBlocked:
    'Hay reservas próximas que pueden necesitar Mercado Pago para cobrar o devolver una seña. Se va a poder desconectar cuando hayan pasado.',
  userId: 'ID de cuenta',
  connectSuccess: 'Mercado Pago conectado exitosamente',
  connectError: 'Error al conectar Mercado Pago',
  connectErrorExpired: 'El enlace de conexión venció. Volver a conectar Mercado Pago.',
  connectErrorDenied: 'Se canceló la conexión con Mercado Pago. Se puede volver a intentar en cualquier momento.',
  connectErrorConflict:
    'No se puede conectar otra cuenta de Mercado Pago mientras haya reservas activas. Cancelarlas primero o conectar la misma cuenta de antes.',
  connectRetry: 'Volver a intentar',
  disconnectSuccess: 'Mercado Pago desconectado',
  disconnectError: 'Error al desconectar Mercado Pago',
  feesTitle: 'Costos de Mercado Pago',
  feesTitleIn: 'Costos de Mercado Pago en',
  feesPlazo: 'Plazo de acreditación',
  feesRate: 'Costo',
  feesDisclaimer:
    'Costos propios de Mercado Pago, sin IVA. El cargo de servicio de Vibe es aparte y lo paga el cliente.',
  feesValidFrom: 'Vigente desde',
  feesSourceLink: 'Ver la fuente',
  feesLoadError: 'No se pudieron cargar los costos de Mercado Pago.',
  feesNotFound: 'Esta provincia no está en la tabla de Mercado Pago:',
  releasePeriodTutorial: 'Cómo cambiar el plazo de acreditación',
} as const;
