export const cash = {
  title: 'Caja',
  // ─── Empty / closed state ───
  closedTitle: 'La caja está cerrada',
  closedDescription: 'Abrir la caja para empezar a registrar ingresos, egresos y cobros en efectivo.',
  openAction: 'Abrir caja',
  // ─── Open-session dialog ───
  openingCash: 'Monto inicial',
  openingCashHint: 'El efectivo que hay en la caja al abrirla.',
  openingNote: 'Nota',
  openSuccess: 'Caja abierta',
  openError: 'Error al abrir la caja',
  // ─── Open session header / summary ───
  openedAt: 'Abierta',
  openingCashLabel: 'Efectivo inicial',
  expectedCash: 'Efectivo esperado',
  incomeTotal: 'Ingresos',
  expenseTotal: 'Egresos',
  bookingPaymentsTitle: 'Cobros de reservas',
  // Booking payments by any method other than cash: shown for the full
  // picture, never part of expected cash.
  otherMethodPaymentsTitle: 'Cobros de reservas por otros medios',
  otherMethodPaymentsNote: 'No suman al efectivo esperado.',
  // Cash handed back by hand for a cancelled booking, subtracted from
  // expected cash — shown only when there was at least one during the
  // session's window (cash-manual-refunds).
  cashManualRefunds: 'Devoluciones en efectivo',
  // ─── Actions ───
  incomeAction: 'Ingreso',
  expenseAction: 'Egreso',
  // The dialog's confirm button: the bare noun read like a heading, not an action.
  incomeSubmit: 'Registrar ingreso',
  expenseSubmit: 'Registrar egreso',
  closeAction: 'Cerrar caja',
  // ─── Movement form dialog ───
  movementCategory: 'Categoría',
  movementMethod: 'Método',
  movementAmount: 'Monto',
  movementNote: 'Nota',
  incomeSuccess: 'Ingreso registrado',
  expenseSuccess: 'Egreso registrado',
  movementError: 'Error al registrar el movimiento',
  // ─── Movement list ───
  movementsTitle: 'Movimientos',
  noMovements: 'Todavía no hay movimientos en esta caja',
  // A payment taken during the session, listed with the movements.
  bookingPaymentRowTitle: 'Cobro de reserva',
  otherPaymentRowTitle: 'Cobro',
  paymentRefundedBadge: 'Devuelto',
  voidAction: 'Anular',
  voidConfirmTitle: 'Anular movimiento',
  voidConfirmDescription:
    'Se va a registrar un movimiento inverso por el mismo monto. Esta acción no se puede deshacer.',
  voidNotePlaceholder: 'Motivo de la anulación (opcional)...',
  voidedBadge: 'Anulado',
  voidOfPrefix: 'Anulación de',
  // Composed after `voidOfPrefix` ("Anulación de ...") when a void's original
  // movement isn't in the currently-loaded list. Its own key instead of
  // reusing `movementsTitle` ("Movimientos"), which read as the nonsensical
  // "Anulación de Movimientos" for one row.
  voidOfUnknownMovement: 'un movimiento',
  voidSuccess: 'Movimiento anulado',
  voidError: 'Error al anular el movimiento',
  categories: {
    other_income: 'Otros ingresos',
    classes: 'Clases',
    tournaments: 'Torneos',
    events: 'Eventos',
    memberships: 'Cuotas y abonos',
    sponsorship: 'Publicidad y sponsors',
    cash_contribution: 'Aporte / cambio',
    supplies: 'Insumos',
    salaries: 'Sueldos',
    services: 'Servicios',
    maintenance: 'Mantenimiento',
    cleaning: 'Limpieza',
    withdrawal: 'Retiro',
    other_expense: 'Otros egresos',
    rent: 'Alquiler del local',
    taxes: 'Impuestos',
    professional_fees: 'Honorarios',
    marketing: 'Marketing',
    bank_fees: 'Comisiones bancarias',
    // System categories: written by the sales and restock flows, never
    // offered on the manual movement form.
    sale: 'Venta',
    restock: 'Reposición',
  },
  kinds: {
    income: 'Ingreso',
    expense: 'Egreso',
  },
  // ─── Close dialog ───
  closeTitle: 'Cerrar caja',
  closeExpectedHint: 'Efectivo esperado',
  countedCash: 'Efectivo contado',
  closeNote: 'Nota',
  closeConfirmWarning: 'Una vez cerrada, esta caja no se puede volver a abrir.',
  closeSuccess: 'Caja cerrada',
  closeError: 'Error al cerrar la caja',
  difference: 'Diferencia',
  surplus: 'Sobrante',
  shortfall: 'Faltante',
  noDifference: 'Sin diferencia',
  // ─── History ───
  historyTitle: 'Historial de cajas',
  noHistory: 'Todavía no se cerró ninguna caja',
  sessionDetailTitle: 'Detalle de caja',
  backToCash: 'Volver a Caja',
  countedCashLabel: 'Contado',
  closedAt: 'Cerrada',
  loadError: 'No se pudo cargar la caja',
  // ─── Section tabs (pos-cashbox T5a) ───
  // The `/cash` screen's tab. It was "Turno", which an owner reads as a
  // booking: the same screen listed "Turnos de hoy" to charge.
  tabs: {
    turno: 'Resumen',
    vender: 'Vender',
    productos: 'Productos',
  },
  // ─── Vender (pos-cashbox T5b) ───
  sellTitle: 'Vender',
  sellNeedsOpenTill: 'Abrir la caja para vender',
  sellGoToShift: 'Ir a la caja',
  sellLoadError: 'No se pudo cargar el catálogo',
  sellSearchPlaceholder: 'Buscar por nombre...',
  sellAllCategories: 'Todas',
  sellNoResults: 'Ningún producto coincide con la búsqueda',
  sellEmptyCatalog: 'Todavía no hay productos activos',
  sellProductsTitle: 'Productos',
  sellAddProducts: 'Cargar productos',
  sellOutOfStock: 'Sin stock',
  sellStockLeftPrefix: 'Quedan',
  cartTitle: 'Carrito',
  cartAddNote: 'Agregar nota',
  // After a tile's cart quantity: "2 en el carrito".
  sellInCartSuffix: 'en el carrito',
  // After a cart line's unit price: "$1.500 c/u".
  cartUnitSuffix: 'c/u',
  balanceLineTitle: 'Saldo del turno',
  cartEmpty: 'El carrito está vacío. Tocar un producto para agregarlo.',
  cartRemove: 'Quitar',
  cartDecreaseAction: 'Restar',
  cartIncreaseAction: 'Sumar',
  cartMaxLinesReached: 'El carrito llegó al máximo: 50 productos distintos o 1.000 unidades de cada uno.',
  cartLineStockWarning: 'Sin stock suficiente',
  cartTotal: 'Total',
  cartMethod: 'Método',
  cartNote: 'Nota',
  cartViewAction: 'Ver carrito',
  cartChargeActionPrefix: 'Cobrar',
  cartChargeSuccess: 'Venta registrada',
  cartChargeError: 'Error al registrar la venta',
  // A charge the server never confirmed; "Cobrar" stays blocked until it is resolved.
  unconfirmedSaleTitle: 'No se pudo confirmar el último cobro',
  unconfirmedSaleItemsOne: 'ítem',
  unconfirmedSaleItemsMany: 'ítems',
  unconfirmedSaleBlocked: 'Está aparte del carrito actual. Para volver a cobrar, hay que reintentarlo o descartarlo.',
  unconfirmedSaleUnknownProduct: 'Producto',
  unconfirmedSaleRetry: 'Reintentar cobro',
  unconfirmedSaleDiscard: 'Descartar',
  unconfirmedSaleDiscardTitle: 'Descartar cobro sin confirmar',
  unconfirmedSaleDiscardDescription:
    'Antes de descartarlo, revisar las ventas de esta caja. Descartar solo si no figura ahí: sus productos y turnos vuelven al carrito. Ante la duda, usar primero «Reintentar cobro».',
  unconfirmedSaleDiscardConfirm: 'No figura, descartar',
  expiredSaleNotice:
    'Pasaron más de 24 horas sin confirmar un cobro y sus ítems volvieron al carrito. Antes de cobrarlos, hay que revisar las ventas del turno.',
  cartDroppedStaleLines: 'Sacamos del carrito productos que ya no están activos.',
  // ─── Turnos de hoy (booking balances at the counter) ───
  bookingsTitle: 'Turnos por cobrar hoy',
  bookingsEmpty: 'No hay turnos con saldo pendiente hoy.',
  bookingsSearchPlaceholder: 'Buscar turno por cliente o cancha...',
  bookingsNoResults: 'Ningún turno coincide con la búsqueda.',
  bookingsLoadError: 'No se pudieron cargar los turnos de hoy',
  bookingRemaining: 'Resta',
  bookingInCart: 'En el carrito',
  balanceLinePrefix: 'Saldo turno',
  balanceChangedNotice: 'Este turno ya cambió. Actualizamos la lista.',
  cartDroppedBalances:
    'Se sacaron del carrito turnos que ya no deben o que no entraban. Los que deben siguen en la lista de hoy.',
  checkoutNothingToCharge: 'Falta al menos un producto o un saldo de turno.',
  bookingNotInComplex: 'El turno no pertenece a este complejo.',
  bookingDuplicateInCheckout: 'Este turno ya está en el cobro.',
  saleVoidSessionClosed:
    'Esta venta cobró saldos de turnos en una caja que ya no está abierta, por eso no se puede anular.',
  saleVoidTooOld: 'Esta venta es anterior a la función de anular cobros de turnos, por eso no se puede anular.',
  saleVoidBookingChanged:
    'Un turno de esta venta cambió después del cobro (se canceló, se devolvió plata o se modificó), por eso no se puede anular.',
  saleBookingsTitle: 'Turnos cobrados',
  saleConfirmationTitle: 'Venta registrada',
  saleConfirmationTotal: 'Total cobrado',
  saleConfirmationMethod: 'Método',
  saleConfirmationStockWarningTitle: 'Revisar stock',
  saleConfirmationDone: 'Listo',
  saleItemNotSellable: 'Este producto ya no está disponible para vender.',
  saleAlreadyVoided: 'Esta venta ya fue anulada.',
  // ─── Session sales list ───
  salesTitle: 'Ventas de esta caja',
  noSales: 'Todavía no se registraron ventas en esta caja',
  saleVoidAction: 'Anular',
  saleVoidedBadge: 'Anulada',
  saleVoidConfirmTitle: 'Anular venta',
  saleVoidConfirmDescription: 'Se va a restaurar el stock vendido y anular el ingreso de esta venta.',
  // The sale collected the balance of a booking: voiding gives it back.
  saleVoidBookingsConfirmDescription:
    'Se anula el cobro de cada turno de esta venta y el turno vuelve a deber ese saldo. Si había productos, se restaura el stock y se anula su ingreso. Solo se puede mientras esta caja siga abierta.',
  saleVoidNotePlaceholder: 'Motivo de la anulación (opcional)...',
  saleVoidSuccess: 'Venta anulada',
  saleVoidError: 'Error al anular la venta',
} as const;
