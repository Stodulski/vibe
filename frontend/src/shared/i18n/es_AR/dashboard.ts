export const dashboard = {
  title: 'Dashboard',
  bookingsToday: 'Reservas hoy',
  totalClients: 'Clientes totales',
  occupancyRate: 'Ocupación',
  revenue: 'Ingresos',
  occupancy: 'Ocupación por horario',
  occupancyHeatmapLabel: 'Mapa de calor de ocupación por hora y día',
  // What a ComparisonBadge is measured against, said out loud for anyone
  // reading the card rather than looking at it.
  versusYesterday: 'ayer',
  versusLastMonth: 'el mes pasado',
  revenueChartWeekLabel: 'Gráfico de ingresos: última semana',
  revenueChartMonthLabel: 'Gráfico de ingresos: último mes',
  revenuePeriodLabel: 'Período de ingresos',
  reportLoadError: 'Error al cargar el reporte',
  reportLoadErrorDescription: 'No se pudieron obtener los datos. Intentar de nuevo.',
  reportNoData: 'Sin datos',
  reportNoDataDescription: 'No hay pagos registrados para este período.',
  upcomingBookings: 'Próximas reservas',
  viewAll: 'Ver todas',
  noUpcoming: 'No hay reservas próximas para hoy',
  newBooking: 'Crear reserva',
  trends: 'Tendencias',
  week: 'Semana',
  month: 'Mes',
  todayRevenue: 'Ingresos de hoy',
  todayIncomeBookings: 'Turnos',
  todayIncomeBar: 'Bar',
  todayIncomeOther: 'Otros',
  // Names what the rows count: today's bookings, by how much of each is paid
  // (owner, 2026-11-11: "Estado de cobro / Pagado (1)" did not say of what).
  paymentStatus: 'Cobro de turnos de hoy',
  // The collection summary counts only bookings with a payment; a day with
  // unpaid bookings still has none, so this names payments, not bookings.
  noCollectionsToday: 'Sin cobros hoy',
  paymentMethodLabel: 'Método de pago',
  // Keyed by the booking's collection_status, which is what
  // GetPaymentSummary groups by since backend split payment_status in two. The two
  // refund labels this map used to carry are gone with the grouping: this
  // card sums payments that are NOT refunded over bookings that are NOT
  // cancelled, so a refund bucket here only ever held collected money filed
  // under a refund name.
  // Short so each row fits one line at 320px beside its amount; the heading
  // already says they are today's bookings.
  paymentStatusLabels: {
    fully_paid: (count: number) => (count === 1 ? '1 pagado' : `${String(count)} pagados`),
    deposit_paid: (count: number) => `${String(count)} con seña`,
    unpaid: (count: number) => `${String(count)} sin pagar`,
  },
  clientsTitle: 'Clientes',
  newClients: 'Nuevos',
  recurringClients: 'Recurrentes',
  topLoyal: 'Top fieles (30 días)',
  noClientData: 'No hay datos de clientes todavía',
  noTopClients: 'Todavía no hay clientes frecuentes',
  increase: 'Aumento',
  decrease: 'Disminución',
  copyLink: 'Copiar enlace',
  linkCopied: 'Enlace copiado al portapapeles',
  linkCopyError: 'No se pudo copiar el enlace. Intentar de nuevo.',
  linkShareError: 'No se pudo compartir el enlace. Intentar de nuevo.',
  exportSuccess: 'Archivo descargado',
  reportLoadingPeriod: (period: string) => `Cargando ${period}…`,
  shareLink: 'Compartir',
  shareLinkText: (complexName: string) => `Para reservar cancha en ${complexName}:`,
  // "Próximos pasos" checklist: what gets a new club its first bookings,
  // then what the public page is missing. Each
  // `why` says what the owner gains, in one line.
  profileChecklist: {
    title: 'Próximos pasos',
    progress: (done: number, total: number) => `${String(done)} de ${String(total)} listos`,
    showPending: (count: number) => `Ver los ${String(count)} pendientes`,
    hidePending: 'Ocultar pendientes',
    items: {
      cover: {
        label: 'Foto de portada',
        why: 'Las fotos hacen que más jugadores elijan el complejo.',
        action: 'Subir la foto de portada',
      },
      logo: {
        label: 'Logo',
        why: 'El logo ayuda a que reconozcan el complejo en Google y en su página.',
        action: 'Subir el logo',
      },
      description: {
        label: 'Descripción',
        why: 'Una descripción clara les cuenta a Google y a los jugadores cómo es el complejo.',
        action: 'Escribir la descripción',
      },
      amenities: {
        label: 'Servicios',
        why: 'Mostrar los servicios ayuda a aparecer ante quienes buscan algo puntual.',
        action: 'Elegir los servicios',
      },
      location: {
        label: 'Ubicación en el mapa',
        why: 'Con la ubicación en el mapa, los jugadores llegan al complejo sin perderse.',
        action: 'Marcar la ubicación',
      },
      phone: {
        label: 'Teléfono de contacto',
        why: 'Un teléfono visible genera confianza a la hora de reservar.',
        action: 'Cargar el teléfono',
      },
      pricedCourt: {
        label: 'Precios de todos los días',
        why: 'Los días sin precio no muestran horarios para reservar.',
        action: 'Cargar los precios',
      },
      firstBookings: {
        label: 'Cargar los turnos de esta semana',
        why: 'Con la semana cargada, los horarios libres se ven de un vistazo.',
        action: 'Cargar un turno',
      },
      shareLink: {
        label: 'Compartir el link de reservas',
        why: 'Con este link, los clientes reservan solos, sin escribirte.',
        action: 'Compartir el link',
      },
      mercadoPago: {
        label: 'Conectar Mercado Pago',
        why: 'Con Mercado Pago conectado, los jugadores pueden pagar la seña al reservar.',
        action: 'Conectar la cuenta de Mercado Pago',
      },
    },
  },
  exportGenericError: 'No se pudo descargar el archivo. Intentar de nuevo.',
  exportTooLarge: 'El período elegido tiene demasiados pagos para exportar. Elegir un rango más corto.',
  exportTimedOut: 'La exportación tardó demasiado y no se pudo completar. Intentar de nuevo en unos minutos.',
  // JOB-06: the async export job's own copy. `exportGenerating` is the
  // button label while a job is pending/running (distinct from
  // `reports.downloading`, the sync fallback's label); `exportExpired`
  // covers the 410 the status route answers once the file's 24h retention
  // has passed.
  exportGenerating: 'Generando el archivo…',
  exportExpired: 'El archivo generado ya venció. Volver a exportarlo.',
  realtimeAccessEnded:
    'Se dejaron de recibir actualizaciones en vivo de este complejo. Si parece un error, recargar la página.',
  realtimeLost: 'Se cortaron las actualizaciones en vivo. Los datos pueden estar desactualizados.',
  // ─── Low-stock alert (pos-cashbox T6) ───
  lowStockTitle: 'Stock bajo',
  lowStockViewProducts: 'Ver productos',
} as const;
