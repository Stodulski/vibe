/**
 * Lo que se sabe de la competencia, con fuente y fecha.
 *
 * Todos los precios están en pesos, que es como los publica cada empresa a
 * quien visita desde Argentina. Una lista en pesos se actualiza sola del lado
 * de ellos y en silencio del nuestro: `VERIFICADO` es lo único que avisa. Al
 * releer una página hay que mover su fecha en el mismo commit, porque las guías
 * la muestran junto a los precios.
 */

/* ────────────────────────── ATC Sports ─────────────────────────── */

export const ATC_FUENTE = 'https://clubes.atcsports.io/precios';
export const ATC_VERIFICADO = '2026-12-31';

/**
 * Los planes que publica ATC Sports, en pesos por mes. `mensual` es pagando mes
 * a mes y `anual` es el precio por mes pagando el año. Los dos `whatsapp` son
 * el mismo plan con WhatsApp PRO. No informan si incluyen IVA.
 */
export const ATC_PLANES = [
  { canchas: '1 a 3', mensual: 75000, anual: 60000, whatsapp: 121000, whatsappAnual: 96500 },
  { canchas: '4 a 6', mensual: 118000, anual: 94000, whatsapp: 186000, whatsappAnual: 148000 },
  { canchas: '7 o más', mensual: 154000, anual: 123000, whatsapp: 244000, whatsappAnual: 195000 },
];

export const ATC_PRUEBA_GRATIS = 'un mes';
export const ATC_DESCUENTO_ANUAL_PORCENTAJE = 20;

/* ─────────────────────────── CanchaFija ─────────────────────────── */

export const CF_FUENTE = 'https://canchafija.com.ar/precios';
export const CF_FUENTE_TERMINOS = 'https://canchafija.com.ar/terminos';
export const CF_VERIFICADO = '2026-12-31';

/** Planes publicados, en pesos por mes. `anualTotal` es lo que se paga junto por un año. */
export const CF_PLANES = [
  { nombre: 'Lite', canchas: 1, mensual: 10000, anualTotal: 120000 },
  { nombre: 'Inicial', canchas: 3, mensual: 18000, anualTotal: 172800 },
  { nombre: 'Pro', canchas: 6, mensual: 25000, anualTotal: 240000 },
  { nombre: 'Club', canchas: 10, mensual: 50000, anualTotal: 480000 },
  { nombre: 'Premium', canchas: 15, mensual: 60000, anualTotal: 576000 },
];

/**
 * El abono puede bajar: los pagos online verificados del complejo suman
 * descuentos en la renovación. Se dice en cada lugar donde se dice que cobran
 * un plan por mes.
 */
export const CF_DESCUENTO_MAXIMO_EN_RENOVACION = 100;

export const CF_PRIMER_MES_GRATIS = true;
export const CF_SIN_COSTO_DE_ALTA = true;
export const CF_SIN_PERMANENCIA = true;

/**
 * Cómo cobran del lado del jugador, citado textual de sus términos.
 *
 * Es el mismo modelo que Vibe —lo paga el que reserva, no el complejo— con una
 * diferencia que vale un párrafo: ellos lo meten adentro del precio mostrado y
 * nosotros lo mostramos aparte. Ninguna de las dos formas es la correcta, y por
 * eso la comparación lo cuenta en vez de puntuarlo.
 */
export const CF_FEE_AL_JUGADOR =
  'Todos los precios mostrados en la plataforma incluyen el fee de uso de la plataforma';

/**
 * No publican el porcentaje del fee. Se buscó en precios y en términos y no
 * está, y tampoco se pudo inferir mirando sus páginas públicas de complejos,
 * porque ninguna muestra el precio de un turno. Afirmar un número acá sería
 * inventarlo.
 */
export const CF_PORCENTAJE_DEL_FEE_PUBLICADO = false;

/** Lo que ellos dicen que tarda configurar el complejo una vez que entrás. */
export const CF_MINUTOS_DE_CONFIGURACION = 15;
/** Mismo soporte en los cinco planes, en días hábiles. */
export const CF_SOPORTE_EN_TODOS_LOS_PLANES = true;
export const CF_SOPORTE_HORARIO = 'lunes a viernes de 9 a 18';
/** Viene incluida en todos los planes, con tope de productos. No es un extra pago. */
export const CF_TIENDA_INCLUIDA = true;
export const CF_TIENDA_TOPE_DE_PRODUCTOS = 50;
/** La política de cancelación la fija cada complejo, no la plataforma. */
export const CF_CANCELACION_LA_FIJA_EL_COMPLEJO = true;
export const CF_REEMBOLSO_DIAS_HABILES = 10;

/* ──────────────────────────── Turnito ───────────────────────────── */

/**
 * Turnito no es software de canchas: es una agenda de turnos para peluquerías,
 * consultorios y gimnasios, que también apunta a clubes. Maneja "agendas", no
 * canchas, y eso es lo que la comparación tiene que explicar antes que el
 * precio.
 *
 * Los montos son de la página de Argentina. Cada país tiene la suya y México
 * cotiza en dólares, así que un precio de acá no vale para allá.
 */
export const TU_FUENTE = 'https://turnito.app/ar/planes/';
export const TU_VERIFICADO = '2026-12-31';

/** Planes de Argentina. `mensual` es con IVA, que es lo que se termina pagando. */
export const TU_PLANES = [
  { nombre: 'Gratuito', mensual: 0, sinIva: 0, comision: 5, reservas: '100 por mes' },
  { nombre: 'Plus', mensual: 12700, sinIva: 10500, comision: 3.5, reservas: '200 por mes' },
  { nombre: 'Advance', mensual: 25900, sinIva: 21400, comision: 1, reservas: 'sin límite' },
  { nombre: 'Pro', mensual: 44500, sinIva: 36800, comision: 0, reservas: 'sin límite' },
];

export const TU_PLAN_GRATIS_NO_VENCE = true;
export const TU_SIN_PERMANENCIA = true;
/** La comisión corre solo sobre lo que se cobra online por Turnito, no sobre efectivo. */
export const TU_COMISION_SOLO_ONLINE = true;
/**
 * La comisión la absorbe el negocio, no el cliente.
 *
 * No hay una frase que lo diga, así que sale de dos hechos: "El dinero va
 * directo a tu cuenta, no pasa por Turnito", y que en una reserva real el que
 * paga ve un total sin ninguna línea de comisión. Es el modelo inverso al
 * nuestro, donde el cargo lo paga quien reserva.
 */
export const TU_LA_COMISION_LA_ABSORBE_EL_NEGOCIO = true;

/**
 * Cuántas agendas permite cada plan, en el orden de TU_PLANES.
 *
 * Importa más que el precio. En su producto un enlace de reserva es UNA agenda:
 * elegís fecha y te aparece una lista plana de horarios, sin nada que nombre
 * una cancha. Si cada cancha es una agenda —y todo indica que sí, aunque ellos
 * no lo escriban con esas palabras— un complejo de seis canchas no entra en los
 * dos planes más baratos.
 */
export const TU_AGENDAS_POR_PLAN = [3, 5, Infinity, Infinity];
/** Verificado entrando a tres páginas de reserva reales, una de ellas un pádel. */
export const TU_SIN_GRILLA_DE_CANCHAS = true;
/** Recurrentes activas por plan; en los dos primeros no figuran. */
export const TU_RECURRENTES_POR_PLAN = [0, 0, 15, Infinity];

/**
 * Playtomic Manager, el software de Playtomic para clubes. Solo lo que se leyó en sus
 * propias páginas el día de PLAYTOMIC_VERIFICADO: los planes y lo que trae cada uno. Los
 * precios de los planes no son públicos, y la comisión por reserva figura solo en su
 * centro de ayuda, que no se pudo leer directo: ninguna de las dos cosas se afirma.
 */
export const PLAYTOMIC_FUENTE = 'https://playtomic.com/es/playtomic-manager';
export const PLAYTOMIC_PRECIOS_FUENTE = 'https://playtomic.com/pricing';
export const PLAYTOMIC_VERIFICADO = '2026-12-01';
/** Los planes que lista su página de precios, sin montos publicados. */
export const PLAYTOMIC_PLANES = ['Standard', 'Professional', 'Champion', 'Master'];

/* ──────────────── Otras plataformas de la tabla de costos ──────────── */

/** ReservoCancha. No informan si los precios incluyen IVA. */
export const RC_FUENTE = 'https://reservocancha.com.ar/';
export const RC_VERIFICADO = '2026-12-31';
export const RC_PLANES = [
  { nombre: 'Free', mensual: 0 },
  { nombre: 'Pro', mensual: 25000 },
  { nombre: 'Business', mensual: 45000 },
];
export const RC_CANCHAS_DEL_PLAN_FREE = 10;

/** Complejo. Precios con IVA; los ajustan en enero y en julio. */
export const CO_FUENTE = 'https://complejo.ar/precios';
export const CO_VERIFICADO = '2026-12-31';
export const CO_PLANES = [
  { nombre: 'Cancha', canchas: '1 a 3', mensual: 59000, anualTotal: 566400 },
  { nombre: 'Club', canchas: '4 a 6', mensual: 99000, anualTotal: 950000 },
  { nombre: 'Arena', canchas: '7 o más', mensual: 119000, anualTotal: 1142400 },
];

/** Chronos: sin abono; la comisión se calcula sobre la seña cobrada online. */
export const CH_FUENTE = 'https://chronos.ar/condiciones';
export const CH_VERIFICADO = '2026-12-31';
export const CH_COMISION_SOBRE_LA_SENA = 4;

/** HayPartido: gratis; los turnos fijos se pagan aparte y sin precio publicado. */
export const HP_FUENTE = 'https://haypartido.com.ar/para-clubes';
export const HP_VERIFICADO = '2026-12-31';
