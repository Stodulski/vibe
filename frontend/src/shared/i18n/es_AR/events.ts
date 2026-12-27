export const events = {
  title: 'Canchas abiertas',
  create: 'Crear evento',
  createDescription: 'Bloquea las canchas en ese horario. La gente se anota de a una y paga online.',
  upcoming: 'Próximos',
  past: 'Pasados',
  listLabel: 'Eventos',
  noUpcoming: 'No hay eventos próximos',
  noUpcomingDescription: 'Crear una cancha abierta o un torneo para que la gente se anote online.',
  noPast: 'No hay eventos pasados',
  // The three selects above the list. They narrow the rows already loaded; no request is made.
  filters: {
    when: 'Cuándo',
    kind: 'Tipo',
    modality: 'Modalidad',
    day: 'Día',
    allKinds: 'Todos',
    kindOpenPlay: 'Canchas abiertas',
    kindTournament: 'Torneos',
    allModalities: 'Todas',
    allDays: 'Todos',
  },
  noMatches: 'No hay eventos con esos filtros',
  noMatchesDescription: 'Probar con otro tipo, modalidad o día.',
  // The type badge on each card of the one list (torneos use the same words).
  // Canchas abiertas are named from their characteristics, never a typed name (S10, S14).
  openPlayTitle: (sport: string) => `Cancha abierta de ${sport}`,
  levelRange: (from: string, to: string) => `${from} a ${to}`,
  levelSolo: (level: string) => `solo ${level}`,
  /** The audience of an open play with no modality and no range. */
  openToEveryone: 'Abierta a todos',
  // The dialog Crear evento opens first: which kind to create.
  typePicker: {
    title: '¿Qué tipo de evento?',
    openPlay: 'Cancha abierta',
    openPlayHint: 'La gente se anota de a una y paga su lugar.',
    tournament: 'Torneo',
    tournamentHint: 'Parejas por categoría, con zonas y cuadro.',
  },
  loadError: 'No se pudieron cargar los eventos',
  spotsTaken: (taken: number, capacity: number) => `${String(taken)} de ${String(capacity)} anotados`,
  courtsCount: (count: number) => (count === 1 ? '1 cancha' : `${String(count)} canchas`),
  cancelledBadge: 'Cancelado',
  fullBadge: 'Completo',
  pricePerPerson: (price: string) => `${price} por persona`,
  endsNextDay: 'Termina al día siguiente',
  // The grid bar, under the hours: "Canchas abiertas - {nombre}".
  blockLabel: (name: string) => `Canchas abiertas - ${name}`,
  blockLabelCompact: 'Canchas abiertas',
  // The grid bar of a tournament match whose pairs are known: "{categoría} - {pareja} vs {pareja}".
  matchPairs: (pair1: string, pair2: string) => `${pair1} vs ${pair2}`,
  matchBlockLine: (category: string, pair1: string, pair2: string) => `${category} - ${pair1} vs ${pair2}`,

  // Create form
  form: {
    sport: 'Deporte',
    modality: 'Modalidad',
    levels: 'Categorías',
    allLevels: 'Todas las categorías',
    levelFrom: 'Desde',
    levelTo: 'Hasta',
    levelPlaceholder: 'Elegir',
    levelsHint: 'Desde es la categoría más fuerte. Solo se anotan jugadores dentro del rango.',
    date: 'Fecha',
    startTime: 'Desde',
    endTime: 'Hasta',
    courts: 'Canchas',
    allCourts: 'Todas las canchas',
    courtsHint: 'Elegir en qué canchas se juega. Quedan sin reservas durante el evento.',
    capacity: 'Cupo',
    capacityHint: 'Cuántas personas se pueden anotar.',
    price: 'Precio por persona',
    priceHint: 'Cada persona paga este monto y el costo del servicio de pago se suma aparte.',
    submit: 'Crear evento',
    createSuccess: 'Evento creado',
    createError: 'No se pudo crear el evento',
    selectDate: 'Elegir la fecha',
  },
  validation: {
    modalityRequired: 'Falta la modalidad: Caballeros, Damas o Mixto',
    levelRangeIncomplete: 'Falta indicar desde y hasta qué categoría, o marcar todas las categorías',
    levelRangeOrder: 'La categoría de "Desde" tiene que ser igual o más fuerte que la de "Hasta"',
    courtsRequired: 'Falta al menos una cancha',
    capacityRange: 'El cupo va de 1 a 500 personas',
    priceRequired: 'Falta el precio por persona',
    pricePositive: 'El precio tiene que ser mayor a 0',
    duration: 'El evento dura entre 30 minutos y 12 horas',
  },
  // A 409 on create names what holds the hours and on which court.
  conflict: {
    title: 'Ese horario no está libre',
    booking: (court: string) => `Ya hay una reserva en ese horario en ${court}.`,
    blocked: (court: string) => `Ese horario está bloqueado en ${court}.`,
    fixed: (court: string) => `Un turno fijo ocupa ese horario en ${court}.`,
    event: (court: string) => `Ya hay otro evento en ese horario en ${court}.`,
    unknown: 'Alguna de las canchas elegidas ya está ocupada en ese horario.',
    hint: 'Cambiar el horario o sacar esa cancha del evento.',
  },

  // Detail
  detail: {
    courts: 'Canchas',
    when: 'Cuándo',
    time: 'Horario',
    capacity: 'Cupo',
    price: 'Precio por persona',
    participants: 'Participantes',
    confirmedCount: (count: number) => (count === 1 ? '1 confirmado' : `${String(count)} confirmados`),
    noParticipants: 'Todavía no se anotó nadie',
    loadError: 'No se pudo cargar el evento',
    cancelledNote: 'Este evento está cancelado.',
    cancelledFreeCourts: 'Las canchas ya están libres.',
    cancelledAt: (date: string) => `Cancelado el ${date}`,
  },
  participant: {
    held: 'Pagando',
    confirmed: 'Pagó',
    cancelledUnpaid: 'Sin pago',
    refunded: 'Reembolsado',
    refundPending: 'Reembolso en curso',
    partialRefund: 'Reembolso parcial',
    cancelledByOwner: 'Cancelado por el complejo',
    cancelledByParticipant: 'Canceló la persona',
    paid: (amount: string) => `Pagó ${amount}`,
    refundedAmount: (amount: string) => `Devuelto ${amount}`,
    call: 'Llamar',
  },

  // The owner taking one participant out of the event (S17).
  withdraw: {
    action: 'Dar de baja',
    actions: (name: string) => `Acciones de ${name}`,
    confirmTitle: (name: string) => `Dar de baja a ${name}`,
    confirmDescriptionPaid:
      'Se libera su lugar. Le devolvemos todo lo que pagó por Mercado Pago, servicio incluido, y le avisamos por email.',
    confirmDescriptionUnpaid:
      'Se libera su lugar. Todavía no pagó, así que no hay nada que devolver. Le avisamos por email.',
    confirmLabel: 'Sí, dar de baja',
    back: 'Volver',
    success: (refunded: boolean) => (refunded ? 'Baja hecha - reembolso en curso' : 'Baja hecha'),
    error: 'No se pudo dar de baja a la persona',
  },

  // Cancel
  cancel: {
    action: 'Cancelar evento',
    confirmTitle: 'Cancelar el evento',
    confirmDescription:
      'Las canchas quedan libres y se cancelan todas las inscripciones. Si alguien ya pagó, le devolvemos todo por Mercado Pago y le avisamos por email si dejó uno.',
    confirmDescriptionPaid: (paid: number) =>
      `Las canchas quedan libres y se cancelan todas las inscripciones. ${
        paid === 1 ? 'A la persona que ya pagó' : `A las ${String(paid)} personas que ya pagaron`
      } les devolvemos todo por Mercado Pago, servicio incluido, y les avisamos por email si dejaron uno.`,
    confirmLabel: 'Sí, cancelar evento',
    back: 'Volver',
    success: (refunded: number) =>
      refunded === 0
        ? 'Evento cancelado'
        : `Evento cancelado - ${String(refunded)} ${refunded === 1 ? 'reembolso en curso' : 'reembolsos en curso'}`,
    error: 'No se pudo cancelar el evento',
  },
} as const;
