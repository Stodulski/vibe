export const instagram = {
  tab: 'Instagram',
  connect: 'Conectar Instagram',
  reconnect: 'Volver a conectar',
  disconnect: 'Desconectar',
  notConnected: 'Instagram no conectado',
  connected: 'Instagram conectado',
  needsReconnect: 'Hay que volver a conectar Instagram',
  description: 'Conectar la cuenta para que Vibe publique historias con los turnos libres en Instagram.',
  needsReconnectDescription:
    'Vibe ya no tiene permiso para publicar en la cuenta. Hay que volver a conectarla para seguir publicando las historias.',
  professionalNote:
    'Tiene que ser una cuenta profesional de Instagram, de empresa o de creador. Si es personal, se cambia gratis desde la configuración de Instagram.',
  disconnectConfirm: '¿Desconectar Instagram? Vibe deja de publicar historias en la cuenta.',
  disconnectSuccess: 'Instagram desconectado',
  disconnectError: 'No se pudo desconectar Instagram. Intentar de nuevo.',
  connectError: 'No se pudo iniciar la conexión con Instagram. Intentar de nuevo.',
  connectUnavailable: 'La conexión con Instagram todavía no está disponible.',
  connectSuccess: 'Instagram conectado. Ya podemos publicar historias en la cuenta.',
  stories: {
    title: 'Historias automáticas',
    description: 'Vibe no publica nada hasta activar alguna de estas historias.',
    daily: 'Turnos libres del día',
    dailyHelp:
      'Una vez por día, a la hora elegida, publicamos una historia con los turnos libres de ese día. Si hay más de dos deportes con turnos libres, los repartimos en varias historias.',
    dailyStartsNote: 'Si se activa después de ese horario, la primera sale mañana.',
    dailyTime: 'Hora de publicación',
    freed: 'Turnos que se liberan',
    freedHelp:
      'Cuando un cliente cancela, publicamos una historia con el turno que quedó libre. Solo para turnos que empiezan entre 1 y 48 horas después, y nada entre las 23:00 y las 08:00. Si cancela el complejo, no publicamos nada.',
    freedCap: 'Máximo por día',
    capOption: (n: number) => `Hasta ${String(n)} por día`,
    save: 'Guardar cambios',
    saved: 'Historias automáticas guardadas.',
    saveError: 'No se pudieron guardar los cambios. Intentar de nuevo.',
    timeOutOfRange: 'El horario tiene que estar entre las 08:00 y las 22:00.',
    capOutOfRange: 'Tienen que ser entre 1 y 10 historias por día.',
    paymentsNotice:
      'Las historias salen solo si el complejo toma reservas online. Para eso hay que conectar Mercado Pago.',
    paymentsNoticeAction: 'Conectar Mercado Pago',
    preview: 'Ver cómo queda la de hoy',
    recentTitle: 'Últimas historias',
    recentEmpty: 'Todavía no publicamos ninguna historia.',
    loadError: 'No se pudieron cargar las historias.',
    kinds: { daily: 'Turnos libres del día', freed: 'Turno liberado' },
    statuses: {
      published: 'Publicada',
      pending: 'Pendiente',
      skipped: 'Omitida',
      failed: 'Falló',
    },
    /** Why a story was skipped, by the server's stable reason code. An unknown code shows no explanation. */
    skipReasons: {
      nothing_to_show: 'no había turnos libres para mostrar',
      disabled: 'estaba apagada',
      account_unusable: 'Instagram desconectado',
      day_passed: 'ya pasó el día',
      too_close: 'faltaba menos de una hora',
      bookings_offline: 'el complejo no tiene Mercado Pago conectado',
    },
    failedReason: 'no se pudo publicar',
  },
  callbackErrors: {
    expired: 'El enlace de conexión venció. Volver a conectar Instagram.',
    denied: 'Se canceló la conexión con Instagram. Se puede volver a intentar en cualquier momento.',
    permission:
      'Falta el permiso para publicar. Hay que volver a conectar Instagram y dejar activada la opción de publicar contenido.',
    failed:
      'Instagram no aceptó la conexión. Revisar que la cuenta sea profesional (se cambia gratis desde la configuración de Instagram) y volver a intentar.',
    unavailable: 'No se pudo comunicar con Instagram. Intentar de nuevo en unos minutos.',
  },
} as const;
