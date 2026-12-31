/**
 * Guías = una pregunta, una URL.
 *
 * No son un blog. Cada guía existe porque es algo que un dueño de complejo
 * busca literalmente en Google antes de saber que Vibe existe, y la home no
 * puede rankear para todas: una página compite por una intención.
 *
 * La forma es siempre la misma y no es decorativa. Primero `respuesta`, que
 * contesta la pregunta completa en un párrafo, con el número adelante. Recién
 * después el desarrollo. Un motor generativo cita unidades que puede extraer
 * enteras, y un párrafo que arranca con "depende de varios factores" no es una.
 *
 * Las preguntas de `faq` son más específicas que las de la home a propósito:
 * repetir la misma pregunta en dos FAQPage duplica el schema y compite contra
 * sí mismo.
 */
/* La extension va explicita porque tests/smoke.mjs importa este archivo con el
   stripping de TypeScript de Node, que a diferencia de Vite no resuelve rutas
   relativas sin extension. `allowImportingTsExtensions` ya esta activo en el
   tsconfig de Astro, asi que del lado del build no cambia nada. */
import {
  COSTOS, PLAZOS, VIGENTE_DESDE, FUENTE, MINIMO, MAXIMO, porcentaje,
  tasaDe, fechaEnTexto, BRECHA_INMEDIATA, IVA, RECARGO_TARJETA_EXTRANJERA,
  RANGO_NACIONAL,
} from './mercadopago-costos.ts';
import { ejemplo, pesos } from './precio.ts';
import type { Autor } from './autores.ts';
import { fechaDeContenido, guardarFechas } from './fecha-de-contenido.ts';
import {
  PLAYTOMIC_PLANES, PLAYTOMIC_PRECIOS_FUENTE,
  ATC_PLANES, ATC_FUENTE, ATC_VERIFICADO, ATC_PRUEBA_GRATIS,
  ATC_DESCUENTO_ANUAL_PORCENTAJE,
  CF_PLANES, CF_FUENTE, CF_VERIFICADO, CF_FEE_AL_JUGADOR, CF_SOPORTE_HORARIO,
  CF_MINUTOS_DE_CONFIGURACION, CF_REEMBOLSO_DIAS_HABILES, CF_DESCUENTO_MAXIMO_EN_RENOVACION,
  TU_PLANES, TU_FUENTE, TU_VERIFICADO, TU_AGENDAS_POR_PLAN,
  RC_PLANES, RC_FUENTE, RC_VERIFICADO, RC_CANCHAS_DEL_PLAN_FREE,
  CO_PLANES, CO_FUENTE, CO_VERIFICADO,
  CH_FUENTE, CH_VERIFICADO, CH_COMISION_SOBRE_LA_SENA,
  HP_FUENTE, HP_VERIFICADO,
} from './competencia.ts';
import {
  filasDeCostoPorReserva, columnasDeCostoPorReserva,
  POR_RESERVA_POCAS, POR_RESERVA_MUCHAS, VECES, VOLUMENES,
} from './costo-por-reserva.ts';
import { CARGO_SERVICIO, CARGO_PUEDE_CAMBIAR } from './precio.ts';

/* Los extremos de la banda, buscados por provincia en vez de tipeados. */
const BA_INMEDIATA = tasaDe('Buenos Aires', 'Al instante');
const BA_LENTA = tasaDe('Buenos Aires', '35 días');
const CHACO_LENTA = tasaDe('Chaco', '35 días');
const e = ejemplo();

/* Va en cada lugar donde se dice que CanchaFija cobra un plan por mes. */
const CF_RENOVACION =
  `los pagos online verificados suman descuentos en la renovación, hasta el ${CF_DESCUENTO_MAXIMO_EN_RENOVACION}%`;

/* Cuántos cargos de servicio por mes igualan el abono más chico de ATC. */
const CARGOS_QUE_IGUALAN_EL_ABONO = ATC_PLANES[0].mensual / CARGO_SERVICIO;

const conAnual = (mensual: number, porMesAlAnio: number) =>
  `${pesos(mensual)} (anual ${pesos(porMesAlAnio)})`;
/* La fecha de la tabla es la de la lectura más vieja: ninguna fila puede decirse más nueva. */
const PRECIOS_VERIFICADOS = [ATC_VERIFICADO, CF_VERIFICADO, TU_VERIFICADO, RC_VERIFICADO, CO_VERIFICADO,
  CH_VERIFICADO, HP_VERIFICADO].sort()[0];
const canchas = (n: number) => `${n} ${n === 1 ? 'cancha' : 'canchas'}`;

/* Una fila por plan. La primera celda empieza con el nombre que usa su fuente, y las demás
   van cortas: la tabla no parte las celdas en varias líneas. */
const filasDePrecios: string[][] = [
  ...ATC_PLANES.map(p => ['ATC Manager', conAnual(p.mensual, p.anual),
    `${p.canchas} canchas`, 'Sin comisiones']),
  ...ATC_PLANES.map(p => ['ATC con WhatsApp PRO', conAnual(p.whatsapp, p.whatsappAnual),
    `${p.canchas} canchas`, 'Sin comisiones']),
  ...CF_PLANES.map(p => [`CanchaFija ${p.nombre}`, conAnual(p.mensual, p.anualTotal / 12), canchas(p.canchas), 'Fee en el precio']),
  ...TU_PLANES.map((p, i) => [`Turnito ${p.nombre}`, pesos(p.mensual),
    Number.isFinite(TU_AGENDAS_POR_PLAN[i])
      ? `${p.reservas.replace(' por mes', '')} al mes, ${TU_AGENDAS_POR_PLAN[i]} agendas`
      : 'Sin límite',
    `${p.comision.toLocaleString('es-AR')}%`]),
  ...RC_PLANES.map(p => [`ReservoCancha ${p.nombre}`, pesos(p.mensual),
    p.mensual === 0 ? `Hasta ${canchas(RC_CANCHAS_DEL_PLAN_FREE)}` : 'No informado', '0%']),
  ...CO_PLANES.map(p => [`Complejo ${p.nombre}`, conAnual(p.mensual, p.anualTotal / 12), `${p.canchas} canchas`, 'Sin cargo']),
  ['Chronos', 'Sin abono', 'No informado', `${CH_COMISION_SOBRE_LA_SENA}% de la seña online`],
  ['HayPartido', 'Gratis', 'No informado', 'No cobra online'],
];

/**
 * One numbered step of a tutorial: what to do, and a desktop capture that already
 * carries its markers (green box and numbered circle) drawn into the pixels.
 *
 * `src` is the file stem under public/, without extension: the page serves
 * `<src>.webp` (plus `<src>-960.webp` for narrow screens) and `<src>.png` as the
 * fallback. width/height are the capture's own pixels, so the frame always has the
 * image's ratio and the browser reserves the box before it loads.
 */
export type Paso = {
  titulo: string;
  texto: string;
  /** Left out only while a step waits for a new capture: one that shows a screen as it no
      longer is would teach the wrong thing, so the step goes text-only until it is recaptured. */
  imagen?: {
    src: string;
    alt: string;
    width: number;
    height: number;
    /** The part of the capture the step talks about, cut at its own size and shown on the
        page instead of the whole screen; the whole capture stays one tap away. */
    recorte?: { src: string; width: number; height: number };
  };
};

export type Bloque =
  | { tipo: 'parrafos'; heading: string; parrafos: string[] }
  /* Only tutorials use steps: a guide answers a question, it does not walk a screen. */
  | { tipo: 'pasos'; heading: string; intro?: string; pasos: Paso[] }
  | { tipo: 'lista'; heading: string; intro?: string; items: string[] }
  | {
      tipo: 'tabla';
      heading: string;
      intro?: string;
      nota?: string;
      /** Una por producto de la tabla: el link y cuándo se leyó. */
      fuentes?: { producto: string; url: string; leido: string }[];
      columnas: string[];
      filas: string[][];
    };

export type GuiaFaq = { question: string; answer: string };

export type Guia = {
  slug: string;
  /** H1 de la página. */
  title: string;
  seoTitle: string;
  metaDescription: string;
  /** La respuesta completa, en un párrafo, antes de cualquier desarrollo. */
  respuesta: string;
  /** Bajada del índice. */
  excerpt: string;
  /* Se escribe una vez, cuando la guia sale. No deriva y no se mueve. */
  datePublished: string;
  /* NO se escribe: sale del hash del contenido (ver fecha-de-contenido.ts).
     Estaba tipeada, y era el mismo bug que perseguimos en todo lo demas con el
     agravante de que ademas viaja en el JSON-LD, donde la frescura se mira. */
  dateModified: string;
  /** Quién la firma; sin autor queda a nombre de Vibe. */
  autor?: Autor;
  /** Cuándo se leyeron los precios ajenos que muestra. No es la fecha del contenido. */
  preciosVerificados?: string;
  /** De dónde salen los datos, si la guía afirma números que no son propios. */
  fuente?: { nombre: string; url: string; nofollow?: boolean };
  /**
   * El tutorial que muestra en el panel lo que esta guía explica.
   *
   * Es el recíproco del campo `guia` de un tutorial, y va escrito a mano en vez
   * de importado: `tutoriales.ts` ya importa el tipo `Bloque` de acá, así que
   * importar de vuelta cerraría el ciclo. Si un slug cambia hay que
   * actualizarlo acá: nada lo chequea.
   *
   * Importa que exista: las guías son las únicas páginas con impresiones
   * propias, así que son la puerta de entrada. Sin esta salida, el que llega
   * buscando una respuesta nunca ve el producto funcionando.
   */
  tutorial?: { slug: string; texto: string };
  /**
   * Marca las guías que comparan Vibe con un competidor concreto.
   *
   * La página las usa para enlazarlas entre sí sin que nadie mantenga la lista:
   * quien está evaluando una alternativa casi siempre está mirando dos o tres a
   * la vez, y hasta ahora tenía que volver al índice para pasar de una a otra.
   * Una comparación nueva se suma sola.
   */
  comparacion?: boolean;
  /** Para la guía que habla del tema y conviene que ofrezca las comparaciones. */
  verComparaciones?: boolean;
  bloques: Bloque[];
  faq: GuiaFaq[];
};

/* La tabla de costos se arma desde el dataset y no se transcribe a mano: es el
   mismo dato que usa la sección de precio de la home, y dos copias del mismo
   número terminan siempre con una desactualizada. */
const filasDeCostos = COSTOS.map(g => [
  g.provincias.join(', '),
  ...g.tasas.map(porcentaje),
]);

const contenido: Omit<Guia, 'dateModified'>[] = [
  {
    slug: 'vibe-o-turnito-para-un-complejo-de-canchas',
    comparacion: true,
    tutorial: { slug: 'grilla-de-reservas', texto: 'Cómo se ve la grilla de reservas de Vibe' },
    title: 'Vibe o Turnito: una agenda o un sistema para tus canchas',
    seoTitle: 'Vibe o Turnito para tu complejo: qué cambia',
    metaDescription:
      'Turnito es una agenda de turnos; Vibe, un sistema para canchas. Qué cambia con varias canchas '
      + 'y quién paga la comisión en cada uno.',
    excerpt:
      'Una agenda no es una grilla. Con varias canchas se nota todos los días, y también en quién paga '
      + 'la comisión.',
    respuesta:
      'Turnito es una agenda de turnos para peluquerías, consultorios, gimnasios y clubes; Vibe es un '
      + 'sistema de gestión para complejos de canchas. La diferencia salta en la pantalla de reserva: '
      + 'en Turnito, el que reserva elige una fecha y ve una lista plana de horarios, sin nada que '
      + 'nombre una cancha; en Vibe ve todas las canchas del día en paralelo. En plata, Turnito tiene '
      + `un plan gratis y planes pagos desde ${pesos(TU_PLANES[1].mensual)} por mes con IVA, y en todos menos el `
      + `más caro cobra una comisión sobre lo que se paga online, que baja de ${TU_PLANES[0].comision} `
      + 'por ciento a cero según el plan y absorbe el complejo. Vibe es gratis para el complejo: el '
      + 'cargo de servicio lo paga el que reserva.',
    datePublished: '2026-09-16',
    preciosVerificados: TU_VERIFICADO,
    fuente: { nombre: 'Turnito, planes de Argentina', url: TU_FUENTE, nofollow: true },
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Con cuatro canchas, una agenda se queda corta',
        parrafos: [
          'Con una cancha, una agenda alcanza. Con cuatro, cada cancha es una agenda aparte: el que '
            + 'reserva entra a una, mira sus horarios y, si no hay lugar, sale y prueba otra. No ve el día '
            + 'completo. En Turnito, la agenda se arma cancha por cancha.',
          'Del lado del complejo pasa lo mismo. Saber cómo viene el sábado lleva una agenda por cancha, '
            + 'en vez de una sola pantalla. Una lista contra una grilla, todos los días.',
          'Y hay un tope que conviene mirar antes que el precio: el plan gratuito no vence, incluye '
            + 'cien reservas por mes y permite tres agendas; el segundo plan sube a cinco. Si cada '
            + 'cancha es una agenda, un complejo de seis canchas arranca recién en el tercer plan, que '
            + `sale ${pesos(TU_PLANES[2].mensual)} por mes con IVA.`,
        ],
      },
      {
        tipo: 'lista',
        heading: 'Lo que Vibe trae para un complejo',
        intro: 'Vibe está hecho para canchas, y se nota en todo lo que pasa alrededor de la reserva:',
        items: [
          'Todas las canchas del día en una grilla, para el complejo y para el que reserva',
          'Seña cobrada con MercadoPago al reservar, y reembolso automático si cancela a tiempo',
          'Cobros en el mostrador: efectivo, transferencia, débito, crédito o QR',
          'Caja por turno con arqueo, y venta de productos con stock',
          'Sin planes por cantidad de canchas: sumar una no cambia nada',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Para quién es cada uno',
        parrafos: [
          'Cuando la prioridad es que el cliente no vea ningún cargo aparte del precio de la cancha, '
            + 'Turnito va al revés que Vibe: la comisión la absorbe el complejo y el que reserva ve un total '
            + 'sin desglose.',
          'Vibe está hecho para complejos que alquilan canchas por hora: el que reserva ve todas las '
            + 'canchas del día en una sola grilla, sin un plan que limite cuántas se cargan. El cargo de '
            + 'servicio lo paga el que reserva, y la caja, los cobros del mostrador y el bar están en el '
            + 'mismo sistema. Usar Vibe es gratis para el complejo, con una cancha o con veinte.',
          'Lo que tiene que resolver el sistema cambia con el deporte: está en <a '
            + 'href="/guias/software-para-canchas-de-padel">software para canchas de pádel</a> y en <a '
            + 'href="/guias/software-para-canchas-de-futbol-5">software para canchas de fútbol 5</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Turnito sirve para un complejo de pádel?',
        answer:
          'Para tomar reservas, sí. Lo que no tiene es una vista con todas las canchas del día juntas: '
          + 'cada cancha es una agenda separada, y el que reserva entra a una por vez.',
      },
      {
        question: '¿La comisión la paga el complejo o el cliente?',
        answer:
          'En Turnito, el complejo: la plata va directo a la cuenta del negocio y el que reserva ve un '
          + 'total sin línea de comisión. Aparte está la de MercadoPago, que cobra siempre a quien recibe '
          + 'el pago, con cualquier plataforma. En Vibe es al revés: la plataforma no le cobra nada al '
          + 'complejo, el cargo de servicio lo paga el que reserva, y lo único que paga el complejo es la '
          + 'comisión de MercadoPago sobre el pago online.',
      },
      {
        question: '¿Esta comparación está actualizada?',
        answer:
          `Los planes se leyeron de su página el ${fechaEnTexto(TU_VERIFICADO)} y el link está arriba. `
          + 'Turnito cambia los precios por país: estos son los de Argentina.',
      },
      {
        question: 'Si sumo canchas, ¿tengo que cambiar de plan en Vibe?',
        answer:
          'No. Vibe no cobra por plan ni por abono, así que sumar una cancha no lleva a nada más caro. '
          + 'En Turnito cada cancha ocupa una agenda, y el plan depende de cuántas haya.',
      },
    ],
  },
  {
    slug: 'vibe-o-canchafija-en-que-se-diferencian',
    comparacion: true,
    tutorial: { slug: 'panel-de-control', texto: 'El panel de control de Vibe, por dentro' },
    title: 'Vibe o CanchaFija: qué comparten y en qué se diferencian',
    seoTitle: 'Vibe o CanchaFija: qué cambia y cuánto cuestan',
    metaDescription:
      `CanchaFija cobra un abono mensual, con descuentos en la renovación de hasta el ${CF_DESCUENTO_MAXIMO_EN_RENOVACION}% `
      + 'por pagos online. Vibe es gratis para el complejo.',
    excerpt:
      `Comparten la reserva, el cobro y el bar. Uno cobra un abono mensual, con descuentos en la renovación de hasta el ${CF_DESCUENTO_MAXIMO_EN_RENOVACION}% `
      + 'por pagos online; el otro no le cobra nada al complejo.',
    respuesta:
      'CanchaFija y Vibe comparten la base: reservas online con cobro por MercadoPago y la gestión del '
      + 'bar o la cantina. La diferencia de plata es el '
      + `abono: CanchaFija le cobra al complejo un plan mensual en pesos según cuántas canchas tenga, `
      + `desde ${pesos(CF_PLANES[0].mensual)} hasta ${pesos(CF_PLANES.at(-1)!.mensual)}, con el primer `
      + `mes gratis y sin permanencia, y ${CF_RENOVACION}. Vibe es gratis para el complejo, e incluye caja por turno con `
      + 'arqueo y venta de productos con stock.',
    datePublished: '2026-09-16',
    preciosVerificados: CF_VERIFICADO,
    fuente: { nombre: 'CanchaFija, planes y precios', url: CF_FUENTE, nofollow: true },
    bloques: [
      {
        tipo: 'lista',
        heading: 'Lo que hacen las dos',
        intro: 'Arranquemos por lo que tienen en común, que es bastante:',
        items: [
          'Reserva online con cobro por MercadoPago',
          'El bar o la cantina: en Vibe, venta de productos con stock y caja por turno con arqueo',
          'Reportes de lo que entra',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Dos formas de cobrarle al que reserva',
        parrafos: [
          'Las dos tienen un cargo que paga el jugador, pero lo muestran distinto. CanchaFija lo dice '
            + `así en sus términos: "${CF_FEE_AL_JUGADOR}". El cargo existe y va adentro del número que ve `
            + 'el jugador, sin desglosar.',
          'Vibe lo muestra aparte: el cliente ve el precio de la cancha y, abajo, el cargo de servicio. '
            + 'Ninguna forma es la correcta. Adentro, la compra es más simple y no se ve de dónde sale; '
            + 'aparte, es más transparente y deja a la vista un número que alguien puede discutir.',
          'Un dato que falta: CanchaFija no publica el porcentaje de su fee, ni en precios ni en '
            + 'términos. No hay forma de calcular de antemano cuánto le cuesta la reserva a tu cliente.',
          'Y hay una comisión que no es de ninguna de las dos: la de MercadoPago, que se queda con una '
            + 'parte de cada pago online, a cargo de quien lo recibe, con cualquier plataforma. Con '
            + `CanchaFija el complejo paga esa comisión más el abono, y ${CF_RENOVACION}. `
            + 'Con Vibe, esa comisión y nada más (ver '
            + '<a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra MercadoPago por una '
            + 'seña</a>).',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cómo elegir',
        parrafos: [
          `Un detalle operativo: CanchaFija dice que la configuración lleva unos ${CF_MINUTOS_DE_CONFIGURACION} `
            + `minutos, y el soporte es el mismo en todos los planes, de ${CF_SOPORTE_HORARIO}. En Vibe la `
            + 'cuenta se crea al momento.',
          'Para alquilar canchas por hora, cobrar la seña y llevar la caja y el bar, las dos sirven y la '
            + `diferencia es el abono. CanchaFija cobra su plan todos los meses, y ${CF_RENOVACION}. `
            + 'Vibe es gratis para el complejo.',
          'Las necesidades de cada deporte están en <a href="/guias/software-para-canchas-de-padel">'
            + 'software de turnos para pádel</a> y <a href="/guias/software-para-canchas-de-futbol-5">'
            + 'software de turnos para fútbol 5</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Cuánto le cobra CanchaFija al jugador por reserva?',
        answer:
          'No está publicado. Sus términos dicen que el fee va incluido en el precio, pero no de cuánto '
          + 'es, y sus páginas públicas no muestran el precio de un turno.',
      },
      {
        question: '¿Cómo funcionan las cancelaciones en CanchaFija?',
        answer:
          'La política la fija cada complejo, no la plataforma. Fuera del plazo que define, o si el '
          + `jugador no se presenta, no hay reembolso; cuando corresponde, puede tardar hasta `
          + `${CF_REEMBOLSO_DIAS_HABILES} días hábiles.`,
      },
      {
        question: '¿Esta comparación está actualizada?',
        answer:
          `Los planes se leyeron de su página el ${fechaEnTexto(CF_VERIFICADO)} y el link está arriba. `
          + 'Son precios en pesos: conviene confirmarlos antes de hacer cuentas finas.',
      },
      {
        question: '¿Vibe me cobra algo si un mes no tengo reservas?',
        answer:
          'No. Vibe no cobra abono ni mínimo, y tampoco cobra sobre la caja o el bar: un mes sin '
          + `reservas es un mes sin ningún cargo de Vibe. CanchaFija cobra un plan mensual, y ${CF_RENOVACION}.`,
      },
    ],
  },
  {
    slug: 'vibe-o-atc-sports-en-que-se-diferencian',
    comparacion: true,
    tutorial: { slug: 'grilla-de-reservas', texto: 'Cómo se ve la grilla de reservas de Vibe' },
    title: 'Vibe o ATC Sports: en qué se diferencian de verdad',
    seoTitle: 'Vibe o ATC Sports: abono fijo o $0 para tu complejo',
    metaDescription:
      'ATC Sports cobra un abono mensual en pesos; Vibe es gratis para el complejo. Qué comparten, '
      + 'qué trae cada uno y cuándo conviene.',
    excerpt:
      'Las dos toman reservas y llevan la caja. La diferencia está en quién paga y cuándo.',
    respuesta:
      'La diferencia principal no está en las reservas, que las dos cubren: está en quién paga. ATC '
      + 'Sports le cobra al complejo un abono mensual fijo, desde '
      + `${pesos(ATC_PLANES[0].mensual)} hasta ${pesos(ATC_PLANES.at(-1)!.mensual)} pagando mes a mes según cuántas `
      + 'canchas tenga, haya reservas o no. Vibe es gratis para el complejo: el cargo de servicio lo paga '
      + 'el cliente, y la comisión de MercadoPago corre con los dos modelos. En alcance, las dos cubren '
      + 'reservas, caja y stock, y cada complejo tiene su propia página pública para que el cliente vea '
      + 'las canchas y reserve.',
    datePublished: '2026-09-16',
    preciosVerificados: ATC_VERIFICADO,
    fuente: { nombre: 'ATC Sports, precios para clubes', url: ATC_FUENTE, nofollow: true },
    bloques: [
      {
        tipo: 'lista',
        heading: 'Lo que hacen las dos',
        intro:
          'Esta es la mayor parte. En estas cosas, elegir una u otra no cambia lo que se puede hacer:',
        items: [
          'Reserva online, sin contestar un solo mensaje',
          'Grilla de turnos con todas las canchas del día',
          'Datos de cada cancha y de cada cliente',
          'Caja y control de stock para lo que se vende en el mostrador',
          'Reportes de lo facturado',
          'Acceso desde el celular',
        ],
      },
      {
        tipo: 'tabla',
        heading: 'Cuánto cuesta ATC Sports',
        intro:
          'Precios por mes en pesos, según la cantidad de canchas. «Manager» es el plan base y «WhatsApp PRO» '
          + 'suma WhatsApp al plan. «Anual» es el precio por mes pagando el año.',
        columnas: ['Canchas', 'Manager', 'Anual', 'WhatsApp PRO', 'Anual'],
        filas: ATC_PLANES.map(p => [p.canchas, ...[p.mensual, p.anual, p.whatsapp, p.whatsappAnual].map(pesos)]),
        nota:
          `Precios verificados el ${fechaEnTexto(ATC_VERIFICADO)} en la página de precios de ATC Sports, `
          + 'que no informa si incluyen IVA. Los pueden cambiar en cualquier momento.',
      },
      {
        tipo: 'parrafos',
        heading: 'La diferencia real: quién paga y cuándo',
        parrafos: [
          'ATC cobra un abono mensual por complejo, en pesos, escalonado por cantidad de canchas. Es '
            + 'previsible: el pago del mes que viene ya se sabe, con un enero flojo o un agosto lleno. '
            + `Ofrece ${ATC_PRUEBA_GRATIS} de prueba gratis y un ${ATC_DESCUENTO_ANUAL_PORCENTAJE}% `
            + 'de descuento pagando el año.',
          'Vibe no cobra abono. El complejo no le paga nada a la plataforma; lo que hay es un cargo de '
            + 'servicio fijo por cada pago online, y lo paga el que reserva. Un mes sin reservas no cuesta '
            + 'un peso de Vibe. La contracara: el cliente ve un importe un poco más alto al reservar.',
          'Hay una comisión que corre con los dos: la de MercadoPago, que se descuenta del pago online a '
            + 'quien lo recibe, con cualquier plataforma. Con ATC se suma al abono; con Vibe es lo único que '
            + 'paga el complejo (ver <a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra '
            + 'MercadoPago por una seña</a>).',
          'Ninguno de los dos modelos es mejor en abstracto. Con Vibe, el complejo le paga cero a la '
            + 'plataforma, tenga cinco reservas en el mes o quinientas: lo que crece con el volumen no es el '
            + 'costo del complejo, es lo que pagan los clientes en total. Con un abono es al revés: la cuota '
            + 'la paga el complejo y es fija. ATC publica que sus precios son «fijos y sin comisiones».',
          'Así que la pregunta no es cuál sale más barato, sino quién conviene que cargue con el costo. '
            + 'Cuando lo importante es no sumarle un cargo a quien reserva, un abono puede convenir, siempre '
            + 'que la plataforma no cobre uno aparte. Eso pesa más cuanto más volumen hay.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cómo elegir sin probar los dos',
        parrafos: [
          'La reserva online, la caja y el stock del bar los tienen las dos por igual.',
          'Lo propio de cada deporte está en <a href="/guias/software-para-canchas-de-padel">qué pide un '
            + 'club de pádel</a> y en <a href="/guias/software-para-canchas-de-futbol-5">qué pide una cancha '
            + 'de fútbol 5</a>.',
          'Cuando lo que hace falta es que la gente reserve y pague la seña sola, la decisión se reduce '
            + 'a quién carga con el costo: el complejo con una cuota fija, o el cliente con un cargo sobre '
            + 'la seña. Cuánto sale un abono por turno según el volumen está calculado, con la tabla '
            + 'completa, en <a href="/guias/cuanto-cuesta-un-sistema-de-reservas-para-canchas">cuánto cuesta '
            + 'un sistema de reservas</a>.',
          'Y para un complejo que está arrancando o con una temporada baja muy baja, el mejor argumento '
            + 'para no tener abono no es el precio: es que no hace falta acertarle a la demanda. Un error de '
            + 'cálculo no cuesta plata todos los meses.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Puedo pasarme de ATC a Vibe sin perder las reservas?',
        answer:
          'Las reservas futuras se cargan a mano desde la grilla, como una reserva telefónica. El '
          + 'historial viejo no se importa: la base de clientes de Vibe se arma sola con las reservas '
          + 'nuevas.',
      },
      {
        question: '¿Vibe tiene prueba gratis?',
        answer:
          'No la necesita: como no hay abono, no hay nada que probar antes de pagar. Con el complejo '
          + 'cargado, ya se usa. El cargo de servicio aparece recién cuando alguien reserva online, y lo '
          + 'paga esa persona.',
      },
      {
        question: '¿Puedo absorber yo el cargo de servicio?',
        answer:
          'El cargo se le suma al cliente al pagar la seña. Para que no lo sienta, se puede bajar el '
          + 'precio de la cancha y compensarlo: es una decisión de precio de cada complejo.',
      },
      {
        question: '¿Esta comparación está actualizada?',
        answer:
          `Los datos de ATC se leyeron de su página el ${fechaEnTexto(ATC_VERIFICADO)} y el link está `
          + 'arriba. Si hay algo distinto de lo que publican hoy, se puede avisar por email o WhatsApp y '
          + 'lo corregimos.',
      },
      {
        question: '¿El cargo de servicio de Vibe se puede comparar con el abono de ATC?',
        answer:
          `Los dos están en pesos, pero se pagan distinto. El cargo es un monto fijo de ${pesos(CARGO_SERVICIO)} `
          + 'por pago online y lo paga quien reserva; el abono de ATC es por mes y lo paga el complejo. '
          + CARGO_PUEDE_CAMBIAR,
      },
    ],
  },
  {
    slug: 'cuanto-cobra-mercadopago-por-una-sena',
    tutorial: { slug: 'configuracion-del-complejo', texto: 'Dónde se conecta Mercado Pago y se define la seña' },
    title: 'Cuánto cobra MercadoPago por cobrar una seña',
    seoTitle: 'Cuánto cobra MercadoPago por una seña: la tabla',
    /* Medida en pixeles, no en caracteres: 768px sobre un limite de 920. El margen
       importa porque el texto se arma desde el dataset, asi que si MercadoPago
       mueve una tasa cambia el largo. */
    metaDescription:
      `MercadoPago se queda con ${porcentaje(MINIMO)} a ${porcentaje(MAXIMO)} más IVA de cada seña, `
      + 'según tu provincia y tu plazo. La tabla oficial, completa.',
    excerpt:
      'La seña entró con menos plata. Cuánto se queda MercadoPago según la provincia y el plazo, y lo '
      + 'que la tabla no dice.',
    respuesta:
      `MercadoPago se queda con entre ${porcentaje(MINIMO)} y ${porcentaje(MAXIMO)} de cada pago, más `
      + 'IVA, al cobrar una seña con Checkout. El número exacto sale de dos cosas: la provincia del '
      + 'domicilio registrado y cuántos días de espera hay para tener la plata disponible. Cobrar al '
      + `instante en Buenos Aires cuesta ${porcentaje(BA_INMEDIATA)}. Esperar 35 días en Chaco cuesta `
      + `${porcentaje(CHACO_LENTA)}. Costos vigentes desde el ${fechaEnTexto(VIGENTE_DESDE)}.`,
    datePublished: '2026-08-24',
    fuente: { nombre: 'MercadoPago, costos de Checkout', url: FUENTE },
    bloques: [
      {
        tipo: 'tabla',
        heading: 'Cuánto cobra según tu provincia y tu plazo',
        intro:
          'MercadoPago parte el país en nueve tarifas. La provincia que cuenta es la del domicilio '
          + 'registrado en la cuenta: no la del complejo ni la del que reserva.',
        nota:
          'Ningún porcentaje incluye IVA ni retenciones. Con tarjetas de crédito extranjeras y tarjeta '
          + `Sucrédito, el costo sube ${RECARGO_TARJETA_EXTRANJERA} puntos.`,
        columnas: ['Provincia', ...PLAZOS],
        filas: filasDeCostos,
      },
      {
        tipo: 'parrafos',
        heading: 'Qué cambia según el plazo',
        parrafos: [
          'El plazo no cambia cuándo se cobra: cambia cuándo se puede usar la plata. El cliente paga el '
            + 'día que reserva. Lo que se elige es cuánto tiempo MercadoPago retiene ese dinero antes de '
            + 'liberarlo.',
          'Entre cobrar al instante y esperar 35 días hay poco más de cinco puntos de la seña. En un '
            + 'complejo que cobra señas todos los días, eso deja de ser un detalle muy rápido.',
          'La pregunta útil no es cuál es más barato: siempre es el plazo más largo. Es si el complejo '
            + 'puede operar con la plata entrando 35 días después de la reserva. Con el pago al profe cada '
            + 'lunes, no alcanza.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cuánto te queda de una seña real',
        parrafos: [
          `Una seña de ${pesos(e.sena)} en Buenos Aires. Al instante, MercadoPago descuenta `
            + `${porcentaje(BA_INMEDIATA)}: ${pesos(e.inmediata.descuento)}, y quedan `
            + `${pesos(e.inmediata.neto)}. A 35 días descuenta ${porcentaje(BA_LENTA)}: `
            + `${pesos(e.masLenta.descuento)}, y quedan ${pesos(e.masLenta.neto)}.`,
          'El ejemplo calcula la comisión solo sobre la seña y no incluye el cargo de servicio. Al cobrar '
            + 'con Vibe, MercadoPago la calcula sobre el pago completo, cargo incluido.',
          `Arriba de eso va el IVA sobre la comisión, del ${IVA}%. Para un responsable inscripto es `
            + 'crédito fiscal y se recupera. Para un monotributista no: es costo real, y la comisión termina '
            + 'saliendo alrededor de un quinto más de lo que dice la tabla.',
          'Es la parte que casi ninguna comparación de plataformas incluye, y la que explica por qué lo '
            + 'que entra nunca coincide con el porcentaje publicado. Para quien además está eligiendo '
            + 'plataforma, hay números reales en <a '
            + 'href="/guias/cuanto-cuesta-un-sistema-de-reservas-para-canchas">cuánto cuesta un sistema de '
            + 'reservas para canchas</a>.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'Lo que la tabla oficial no dice',
        intro: 'Tres cosas que no están en el porcentaje y sí en el resumen de cuenta:',
        items: [
          `El IVA sobre la comisión. Los porcentajes publicados son sin IVA, y el IVA de la comisión es `
            + `${IVA}%.`,
          'Las retenciones impositivas, que dependen de la condición fiscal y de la provincia, no de '
            + 'MercadoPago.',
          `El recargo de ${RECARGO_TARJETA_EXTRANJERA} puntos con tarjetas de crédito extranjeras y `
            + 'tarjeta Sucrédito, que en un complejo con turistas deja de ser un caso raro.',
        ],
      },
    ],
    faq: [
      {
        question: '¿La comisión de MercadoPago la paga el complejo o el cliente?',
        answer:
          'La paga quien cobra: el complejo. MercadoPago la descuenta antes de que el pago llegue a la '
          + 'cuenta, así que nunca se ve salir: simplemente entra menos. Al cobrar con Vibe, el pago '
          + 'online es la seña más el cargo de servicio que paga el cliente, y MercadoPago calcula su '
          + 'porcentaje sobre ese total antes de separar la parte de Vibe. Vibe, en cambio, es gratis para '
          + 'el complejo.',
      },
      {
        question: '¿Puedo cambiar el plazo de acreditación después?',
        answer:
          'Sí. Se cambia en la sección de costos y cuotas de la cuenta de MercadoPago, en cualquier '
          + 'momento. Aplica a los cobros nuevos, no a los que ya están en curso.',
      },
      {
        question: '¿Por qué mi provincia paga distinto que la de al lado?',
        answer:
          'Porque la diferencia es impositiva, no comercial: cada provincia aplica su esquema y '
          + 'MercadoPago lo traslada al costo publicado. Por eso hay nueve tarifas y no una. Entre el '
          + `grupo más caro y el más barato hay ${BRECHA_INMEDIATA.toFixed(2).replace('.', ',')} puntos `
          + 'en la acreditación inmediata.',
      },
      {
        question: '¿Es lo mismo si cobro con link de pago o con QR?',
        answer:
          'No. Cada producto de MercadoPago tiene su tabla. Esta es la de Checkout, que es lo que usa '
          + 'una seña pagada desde la página del complejo; link de pago, QR y Point publican costos '
          + 'distintos. Y con un cobro en el mostrador por QR o tarjeta, registrado en la caja de Vibe, '
          + 'Vibe no suma nada: solo está el costo del medio usado.',
      },
      {
        question: '¿Cuándo cambian estos porcentajes?',
        answer:
          'Cuando MercadoPago los actualiza, sin aviso y sin frecuencia fija. Los de esta página rigen '
          + `desde el ${fechaEnTexto(VIGENTE_DESDE)}. Antes de decidir el plazo conviene confirmarlos en `
          + 'la cuenta, donde figura la tarifa que corresponde.',
      },
    ],
  },
  {
    slug: 'cuanto-cuesta-un-sistema-de-reservas-para-canchas',
    verComparaciones: true,
    tutorial: { slug: 'precios-por-horario', texto: 'Cómo se cargan los precios por horario en el panel' },
    title: 'Cuánto cuesta de verdad un sistema de reservas para canchas',
    seoTitle: 'Cuánto cuesta un sistema de reservas de canchas',
    metaDescription:
      'Precios en pesos de sistemas de reservas para canchas, con fuente y fecha: abono, comisión por '
      + 'cobro o cargo que paga quien reserva.',
    excerpt:
      `El precio de lista no dice nada sin el volumen. La misma cuota sale ${VECES} veces más cara por `
      + `reserva con ${VOLUMENES[0]} turnos al mes que con ${VOLUMENES.at(-1)}.`,
    respuesta:
      'Los sistemas de reservas para canchas cobran de formas distintas: un abono mensual según las '
      + 'canchas, planes gratis con tope o con comisión sobre lo que se cobra online, una comisión sobre la '
      + 'seña o un cargo que paga quien reserva. Con un abono, lo que sale cada turno depende del volumen: '
      + `${pesos(ATC_PLANES[0].mensual)} por mes (ATC, de 1 a 3 canchas) son ${pesos(POR_RESERVA_POCAS)} por `
      + `reserva con ${VOLUMENES[0]} al mes y ${pesos(POR_RESERVA_MUCHAS)} con ${VOLUMENES.at(-1)}. En Vibe el `
      + `complejo no paga abono, y quien reserva online paga ${pesos(CARGO_SERVICIO)} de cargo de servicio.`,
    datePublished: '2026-08-24',
    preciosVerificados: PRECIOS_VERIFICADOS,
    fuente: { nombre: 'ATC Sports, precios de la cuenta por reserva', url: ATC_FUENTE, nofollow: true },
    bloques: [
      {
        tipo: 'tabla',
        heading: 'Precios de los sistemas de reservas',
        intro:
          'Lo que publica cada empresa, en pesos por mes. «Anual» es el precio por mes pagando el año. Para '
          + `comparar: en Vibe el complejo no paga abono y quien reserva online paga ${pesos(CARGO_SERVICIO)} de `
          + 'cargo de servicio.',
        columnas: ['Plan', 'Precio por mes', 'Canchas o tope', 'Cobro por reserva'],
        filas: filasDePrecios,
        nota:
          `Precios verificados el ${fechaEnTexto(PRECIOS_VERIFICADOS)}. ATC, CanchaFija y ReservoCancha no informan `
          + 'si incluyen IVA. Complejo los publica con IVA y los ajusta en enero y en julio. Turnito se muestra '
          + `con IVA; sin IVA son ${TU_PLANES.slice(1).map(p => pesos(p.sinIva)).join(' / ')}. En CanchaFija, el `
          + `fee de la plataforma va incluido en el precio que se muestra, y ${CF_RENOVACION}. La comisión de `
          + 'Chronos la absorbe el complejo o se traslada al jugador. ReservoCancha suma caja y stock desde el '
          + 'plan Pro. En HayPartido los turnos fijos tienen '
          + 'costo, sin precio publicado.',
        fuentes: [
          { producto: 'ATC', url: ATC_FUENTE, leido: ATC_VERIFICADO },
          { producto: 'CanchaFija', url: CF_FUENTE, leido: CF_VERIFICADO },
          { producto: 'Turnito', url: TU_FUENTE, leido: TU_VERIFICADO },
          { producto: 'ReservoCancha', url: RC_FUENTE, leido: RC_VERIFICADO },
          { producto: 'Complejo', url: CO_FUENTE, leido: CO_VERIFICADO },
          { producto: 'Chronos', url: CH_FUENTE, leido: CH_VERIFICADO },
          { producto: 'HayPartido', url: HP_FUENTE, leido: HP_VERIFICADO },
        ],
      },
      {
        tipo: 'tabla',
        heading: 'Lo que te sale cada reserva con un abono fijo',
        intro:
          'La cuota dividida por los turnos del mes. Es la cuenta que ninguna página de precios hace, y '
          + 'la única que dice si conviene. No incluye la comisión de MercadoPago: esa se paga aparte, a '
          + 'quien recibe la plata, con cualquier plataforma que cobre online.',
        nota:
          'Cuenta hecha con el abono de ATC Manager pagando mes a mes, verificado el '
          + `${fechaEnTexto(ATC_VERIFICADO)}, repartido entre todas las reservas del mes.`,
        columnas: columnasDeCostoPorReserva,
        filas: filasDeCostoPorReserva,
      },
      {
        tipo: 'parrafos',
        heading: 'Por qué el abono castiga al complejo chico',
        parrafos: [
          `Entre el volumen más bajo y el más alto de esa tabla hay ${VECES} veces de diferencia por `
            + 'reserva, con la misma cuota. El abono no sabe si el mes fue bueno o malo: se paga igual.',
          'Y pega donde más duele, porque los meses malos son justo cuando menos margen hay. Un enero '
            + 'flojo o dos semanas de lluvia no bajan la cuota, y del lado de los ingresos lo único que '
            + 'mueve la aguja es <a href="/guias/como-llenar-los-horarios-vacios-de-un-complejo">llenar los '
            + 'horarios que quedan vacíos</a>.',
          'La contracara, que es real: el abono es previsible. El pago del mes que viene se sabe de '
            + 'antemano, y para presupuestar eso vale. Un cargo por reserva acompaña al volumen: cuantas más '
            + 'reservas online, más cargos suman en total.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'El otro modelo: quién paga qué',
        parrafos: [
          'Vibe no cobra abono: el complejo no le paga nada fijo, haya reservas o no. Lo que hay es un '
            + `cargo de servicio fijo de ${pesos(CARGO_SERVICIO)} por pago online, sin importar cuánto sea `
            + `la seña, que paga el cliente que reserva y no el complejo. ${CARGO_PUEDE_CAMBIAR}`,
          'Ese cargo es lo único que cobra Vibe, y solo en una reserva online. La caja, la venta de '
            + 'productos con stock y lo que se cobra en el mostrador (efectivo, transferencia, débito, '
            + 'crédito o QR) no tienen ningún cargo de Vibe. Un abono como el de ATC también los incluye, '
            + 'así que en eso los dos modelos empatan.',
          `Con los dos precios en pesos se puede hacer una cuenta. Con ${CARGOS_QUE_IGUALAN_EL_ABONO} pagos online `
            + `en el mes, los cargos que pagan los clientes suman ${pesos(ATC_PLANES[0].mensual)}, lo mismo que `
            + 'el abono de ATC para 1 a 3 canchas pagando mes a mes. Con menos pagos suman menos; con más, '
            + 'suman más. La cuenta no incluye la comisión de MercadoPago, y no cambia quién paga: el abono '
            + 'lo paga el complejo y el cargo, quien reserva.',
          'Del lado del complejo: con los dos modelos está la comisión de MercadoPago sobre lo que se '
            + 'cobra online (ver <a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra '
            + 'MercadoPago por una seña</a> según la provincia), no sobre el precio total de la cancha. Con '
            + 'Vibe, el pago online incluye el cargo de servicio, así que esa comisión se calcula sobre un '
            + 'poco más. Lo que queda de diferencia es el abono: con ATC, una cuota fija haya '
            + 'reservas o no; con Vibe, cero.',
          'Del lado del cliente: en un modelo de abono la cuota la paga el complejo, y si además se le cobra '
            + 'algo a quien reserva depende de cada plataforma. Con Vibe, quien reserva paga la cancha más '
            + `${pesos(CARGO_SERVICIO)}.`,
          'La salvedad que conviene tener presente: una cuota fija repartida entre las reservas se abarata '
            + 'con el volumen. Un cargo por reserva no baja nunca. Con la cuota de '
            + `${pesos(ATC_PLANES[0].mensual)}, desde ${CARGOS_QUE_IGUALAN_EL_ABONO + 1} reservas al mes la parte `
            + `de cada una queda por debajo de ${pesos(CARGO_SERVICIO)}.`,
          'Sin vueltas: el cargo por reserva le saca el costo fijo al complejo y se lo pasa al que '
            + 'reserva. Para el complejo, cero es menos que cualquier abono. Para el cliente, depende de '
            + 'cuánto valga para él reservar y pagar desde el celular en vez de llamar.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'Lo que ninguna página de precios te dice',
        intro: 'Tres cosas que no están en la lista y sí en la cuenta a fin de mes:',
        items: [
          'La comisión de MercadoPago corre con los dos modelos. Al cobrar señas online, MercadoPago se '
            + 'lleva lo suyo, con abono o sin él.',
          'El abono suele ir escalonado por canchas: sumar una puede saltarte de plan sin que cambie '
            + 'nada más.',
          'El precio más bajo anunciado suele ser pagando el año por adelantado. Mes a mes cuesta más, y '
            + 'es el número a comparar cuando no hay intención de adelantar doce meses.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Conviene pagar el año por adelantado?',
        answer:
          `Sale más barato por mes: en ATC, el plan de 1 a 3 canchas pasa de ${pesos(ATC_PLANES[0].mensual)} a `
          + `${pesos(ATC_PLANES[0].anual)} por mes pagando el año. Lo que se compra con ese descuento `
          + 'es quedarse un año. La pregunta real es qué pasa si a los tres meses resulta que no era lo '
          + 'que hacía falta.',
      },
      {
        question: '¿Cuántas reservas por mes hace un complejo típico?',
        answer:
          'Depende demasiado de las canchas y de la ocupación como para dar un número honesto. Lo mejor '
          + 'es contar los turnos del último mes en el cuaderno o la planilla y usar ese número contra la '
          + 'tabla. Es el dato propio, no el promedio de nadie.',
      },
      {
        question: '¿El cargo por reserva no espanta a los clientes?',
        answer:
          'Se ve antes de pagar, no después: el que llega a la pantalla de pago ya sabe cuánto es. Lo '
          + 'que puede frenarlo es el total, no una sorpresa. Y si cancela dentro del plazo, el cargo '
          + 'se le devuelve junto con la seña.',
      },
      {
        question: '¿Hay sistemas gratis de verdad?',
        answer:
          'Hay planes gratuitos con tope de canchas o de reservas, y pruebas por tiempo limitado. Antes '
          + 'de contarlos como gratis, conviene mirar dos cosas: qué pasa al superar el tope, y si cobrar '
          + 'señas online está incluido o es un extra. Vibe es gratis para el complejo, sin planes ni '
          + 'abono: el cargo de servicio lo paga el que reserva online, y la comisión de MercadoPago corre '
          + 'aparte, como con cualquiera.',
      },
      {
        question: '¿El cargo de Vibe baja si tengo mucho volumen?',
        answer:
          `No. Es un monto fijo de ${pesos(CARGO_SERVICIO)} por pago online: no cambia con el volumen. `
          + 'Un abono, en cambio, se abarata por reserva cuantos más turnos hay. Justo al revés. '
          + CARGO_PUEDE_CAMBIAR,
      },
    ],
  },
  {
    slug: 'como-llenar-los-horarios-vacios-de-un-complejo',
    tutorial: { slug: 'panel-de-control', texto: 'El mapa de ocupación que muestra tus horas muertas' },
    title: 'Cómo llenar los horarios vacíos de tu complejo',
    seoTitle: 'Horarios vacíos en tu complejo: cómo llenarlos',
    /* Esta guía es el género donde se inventan estadísticas ("+30% de ocupación
       en 60 días"). No hay ninguna propia que mostrar acá, así que lo único que
       se afirma es el mecanismo. Los porcentajes que sí aparecen son los del
       cargo y los de MercadoPago, y salen de las constantes, no del teclado. */
    metaDescription:
      'Las horas muertas no se llenan con promociones: se llenan con diagnóstico, reserva sin teléfono '
      + 'y seña. Cinco pasos, sin estadísticas inventadas.',
    excerpt:
      'El martes a las diez vacío no es mala suerte. Qué mirar, en qué orden, y qué hacer hoy con cada '
      + 'franja que quedó libre.',
    respuesta:
      'No se llenan con una promoción: se llenan sacando del medio, una por una, las cosas que frenan '
      + 'una reserva. Primero, mirar una semana de datos reales para saber qué horas están vacías de '
      + 'verdad y en qué cancha. Después, lograr que se pueda reservar sin hablar con nadie, a cualquier '
      + 'hora. Después viene la seña, que es lo que convierte un "te aviso" en un turno. Después, ese link '
      + 'va donde la gente ya busca al complejo. Y al final, volver sobre los que ya vinieron, que son los '
      + 'más baratos de traer. Ninguno de los cinco pasos necesita Vibe: necesitan estar hechos.',
    datePublished: '2026-09-15',
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Primero: cuáles son tus horas muertas de verdad',
        parrafos: [
          '"A la mañana está vacío" es una impresión, no un dato, y casi siempre es media verdad: lo '
            + 'que está vacío es el martes a las diez, no la mañana. La diferencia importa. Una '
            + 'promoción para toda la mañana regala descuento en los turnos que se vendían igual, y '
            + 'deja el martes como estaba.',
          'Lo que hace falta es una semana entera, anotada hora por hora y cancha por cancha. Sirve un '
            + 'cuaderno. Lo que no sirve es el recuerdo: el recuerdo guarda los sábados llenos y se olvida '
            + 'de los martes.',
          'Después hay que separar dos cosas que se mezclan siempre: los días de semana y el fin de '
            + 'semana. Un complejo puede tener el sábado casi lleno y el miércoles casi vacío, y dar un '
            + 'promedio decente que no describe ninguno de los dos. La ocupación promedio es el número que '
            + 'menos sirve.',
          'En Vibe el panel ya arma parte de eso: el mapa de calor cruza hora del día contra día de la '
            + 'semana y marca el pico, el calendario muestra el día cancha por cancha, y el reporte mensual '
            + 'abre las reservas y la plata por cancha. Nada de eso dice qué hacer; dice dónde mirar.',
          'Qué hacer: anotar una semana completa, hora por hora y cancha por cancha, y marcar las '
            + 'franjas vacías. Esas franjas son el problema, no "la mañana".',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Que se pueda reservar sin que nadie atienda',
        parrafos: [
          'Una parte de los turnos vacíos no está vacía porque nadie los quiera: está vacía porque '
            + 'cuando alguien quiso reservar, no había con quién hablar. El mensaje entra a las once de la '
            + 'noche, la respuesta sale a las nueve de la mañana, y a esa hora esa persona ya jugó en otro '
            + 'lado.',
          'Cuántas reservas se pierden así no lo sabemos y no lo vamos a inventar: depende de cada '
            + 'complejo y de su horario. Lo que sí se puede medir, en el propio teléfono, es cuántos '
            + 'mensajes de reserva entraron fuera del horario de respuesta.',
          'El mecanismo no tiene vuelta. Con una página donde se ve la grilla libre y se reserva sin '
            + 'esperar respuesta, la reserva entra cuando entra y el turno deja de depender de que haya '
            + 'alguien despierto. El trabajo real no es el software: es tener la grilla cargada de verdad, '
            + 'con horarios y precios al día. Una página que muestra libre un horario que no lo está hace '
            + 'más daño que no tener página.',
          'Qué hacer: contar en el WhatsApp del complejo los mensajes de reserva que entraron fuera de '
            + 'horario esta semana. Ese número es propio, es real, y es el tamaño de lo que se está '
            + 'perdiendo.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'La seña es lo que separa un turno de un "te aviso"',
        parrafos: [
          'Reservar sin poner nada no cuesta nada, y lo que no cuesta nada se cancela sin avisar. La seña '
            + 'es un filtro: separa al que tanteaba del que va a ir.',
          'Y filtra para los dos lados. Al que iba a ir no lo espanta, porque ya pensaba pagar. Al que '
            + 'estaba tanteando lo saca de la grilla ahora, cuando todavía se puede vender ese turno, y no a '
            + 'las ocho de la noche, cuando ya no hay a quién vendérselo.',
          'Con Vibe, el complejo no paga abono ni costo fijo. Al que reserva se le suma un cargo de '
            + `servicio fijo de ${pesos(CARGO_SERVICIO)} por pago online, sea cual sea la seña, y lo paga `
            + `esa persona, no el complejo. ${CARGO_PUEDE_CAMBIAR} Si cancela dentro de la ventana `
            + 'configurada, MercadoPago le devuelve la seña solo, y el cargo de servicio vuelve con ella.',
          'Aparte está la comisión de MercadoPago, que esa sí la paga el complejo: se descuenta del pago '
            + `online antes de que llegue a la cuenta, y va ${RANGO_NACIONAL} más IVA según la provincia y `
            + 'el plazo elegido. La tabla completa está en <a '
            + 'href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra MercadoPago por una seña</a>.',
          'Qué hacer: definir un porcentaje de seña y una ventana de cancelación, y escribirlos donde la '
            + 'gente reserva. Una regla escrita se discute mucho menos que una que hay que explicar por '
            + 'teléfono cada vez.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'Dónde te tienen que encontrar',
        intro:
          'El que busca cancha un viernes a la tarde no entra a tu web: busca en Google, mira Instagram '
          + 'o manda un WhatsApp. En los tres tiene que estar el mismo link, y tiene que llevar a la '
          + 'grilla donde se reserva, no a una portada.',
        items: [
          'La ficha de Google del complejo. Es lo que aparece cuando alguien busca canchas más el nombre '
            + 'del barrio, y suele estar a medias: sin horarios, sin fotos, con el teléfono como único '
            + 'contacto. El campo del sitio web tiene que apuntar a donde se reserva.',
          'La bio de Instagram. Un link: el de reservar. Con cinco, el que importa se pierde; y si el '
            + 'único llamado es "mandar un DM", todo vuelve a depender de que alguien conteste.',
          'El WhatsApp del complejo. El mensaje automático de bienvenida es el lugar más barato que '
            + 'existe para poner el link: contesta solo, a cualquier hora, a alguien que ya está escribiendo.',
          'El mismo link en los tres. Si Google, Instagram y WhatsApp llevan a tres lugares distintos, '
            + 'no hay forma de saber cuál funciona y el que reserva no sabe cuál es el oficial.',
          'Qué hacer: abrir los tres y revisar si llevan al mismo lado. El que no tenga link es, hoy, el '
            + 'que está mandando gente al teléfono.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Los que ya vinieron son los más baratos de traer',
        parrafos: [
          'Conseguir un cliente nuevo cuesta plata o cuesta tiempo. Traer de vuelta a uno que ya jugó en '
            + 'la cancha, que sabe dónde queda y cuánto sale, cuesta un mensaje.',
          'La lista ya existe, aunque esté repartida entre el cuaderno y el historial de WhatsApp. Lo '
            + 'que falta es ordenarla en tres montones: el que viene todas las semanas, el que vino varias '
            + 'veces y hace rato que no aparece, y el que reservó y no se presentó. Son tres conversaciones '
            + 'distintas y merecen tres mensajes distintos.',
          'Al habitué no hay que venderle nada: hay que ofrecerle el turno fijo. Al que dejó de venir se '
            + 'le escribe una vez, sin promoción, preguntando si pasó algo, y la respuesta suele contar algo '
            + 'del complejo que no estaba a la vista. Al que no se presentó se le pide seña la próxima vez, '
            + 'y listo.',
          'En Vibe la ficha de cada cliente guarda sus reservas, sus ausencias y su asistencia, y el '
            + 'panel separa a los nuevos de los recurrentes y muestra los que más vienen. Sin Vibe, la misma '
            + 'información está en el cuaderno: da más trabajo sacarla, no es imposible.',
          'Para elegir con qué herramienta hacer todo esto, los precios de las plataformas están '
            + 'comparados con números en <a '
            + 'href="/guias/cuanto-cuesta-un-sistema-de-reservas-para-canchas">cuánto cuesta un sistema de '
            + 'reservas para canchas</a>.',
          'Qué hacer: sacar del historial a los que venían seguido y hace rato que no aparecen, y '
            + 'escribirles uno por uno. Sin lista de difusión: un mensaje reenviado se nota y no se contesta.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Cuánto tiempo hay que medir antes de tocar algo?',
        answer:
          'Una semana entera y de corrido, como mínimo, porque hacen falta los siete días. Con un mes '
          + 'anotado, mejor: recién ahí se ve si el martes flojo es todos los martes o fue ese martes. Lo '
          + 'que no sirve es medir tres días buenos y decidir con eso.',
      },
      {
        question: '¿Pedir seña no me hace perder reservas?',
        answer:
          'Pierde las que se iban a caer igual, que es distinto. Lo que cambia es cuándo queda claro que '
          + 'el turno se cayó: con seña, al momento de reservar, porque el que no pensaba ir no llega a '
          + 'pagar; sin seña, cuando el turno ya pasó y la cancha quedó vacía.',
      },
      {
        question: '¿Esto sirve si no uso ningún sistema de reservas?',
        answer:
          'Sí. Los cinco pasos son de gestión, no de software: medir una semana, tener una forma de '
          + 'reservar que no dependa de que alguien conteste, pedir seña, poner el mismo link en los tres '
          + 'lugares de búsqueda y volver sobre los que ya vinieron. Un sistema los hace más rápido y '
          + 'ahorra transcribir; ninguno de los cinco lo inventa.',
      },
      {
        question: '¿Por dónde empiezo si tengo una sola cancha?',
        answer:
          'Por el segundo paso. Con una cancha el diagnóstico está en la cabeza y es difícil equivocarse '
          + 'demasiado, así que lo que más rinde es que se pueda reservar sin que nadie atienda: con una '
          + 'sola cancha, cada turno que se pierde por un mensaje sin contestar es un pedazo grande del '
          + 'día.',
      },
      {
        question: '¿Cómo sé si lo que hice funcionó?',
        answer:
          'Comparando las mismas franjas contra la semana anotada antes de tocar nada, no la ocupación '
          + 'general. Si el cambio fue para el martes a la mañana, hay que mirar el martes a la mañana. El '
          + 'promedio del complejo se mueve por el clima, los feriados y el mes del año: sirve para todo '
          + 'menos para saber si el cambio hizo algo.',
      },
    ],
  },
  {
    slug: 'software-para-canchas-de-padel',
    tutorial: { slug: 'canchas-abiertas', texto: 'Cómo publicar una cancha abierta para que los jugadores se anoten' },
    title: 'Software para canchas de pádel: qué tiene que resolver en tu club',
    seoTitle: 'Software y sistema de turnos para canchas de pádel',
    metaDescription:
      'Qué tiene que hacer un software para un club de pádel: reservas con seña, partidos abiertos, '
      + 'torneos y caja. Y cómo lo resuelve Vibe, gratis.',
    excerpt:
      'Reservas con seña, partidos que se arman solos, torneos por parejas y la caja del día. Lo que '
      + 'tiene que resolver el sistema de un club de pádel.',
    respuesta:
      'Un software para canchas de pádel tiene que resolver cuatro cosas del día a día de un club. Que '
      + 'los clientes reserven y paguen la seña sin mandar mensajes. Que los que no tienen con quién jugar '
      + 'se anoten a un partido y completen la cancha. Que un torneo por parejas se arme sin planillas. Y '
      + 'que la caja cierre sin sumar a mano. Vibe es un sistema de turnos y gestión que hace las cuatro '
      + 'en un mismo panel, y es gratis para el club: el cargo de servicio lo paga quien reserva online.',
    datePublished: '2026-11-30',
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Reservas con seña, desde el celular',
        parrafos: [
          'Tu club tiene una página propia con sus canchas y sus horarios libres. El jugador elige '
            + 'cancha y hora, paga con Mercado Pago la seña que fija el club, o el total si no hay seña, y la '
            + 'reserva queda confirmada. No necesita bajarse una app ni crearse una cuenta.',
          'La plata de la seña cae directo en tu cuenta de Mercado Pago. Si el jugador cancela dentro '
            + 'del plazo fijado, la seña le vuelve sola. Si cancela tarde, la seña queda en el club.',
          'Los precios pueden cambiar según el día y el horario. La cancha con luz de la noche puede '
            + 'costar distinto que la de la siesta, y la página muestra el precio que corresponde.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Partidos abiertos para completar la cancha',
        parrafos: [
          'En pádel pasa mucho: dos amigos quieren jugar y les faltan dos. Las canchas abiertas son un '
            + 'horario publicado con las canchas que hagan falta, el cupo y el precio. Los jugadores se '
            + 'anotan desde tu página y pagan al anotarse.',
          'Esas canchas quedan bloqueadas para otras reservas mientras dura la convocatoria. Si al final '
            + 'se cancela, a cada jugador le vuelve lo que pagó.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Torneos por parejas, con cuadro y resultados',
        parrafos: [
          'Con las categorías armadas, las parejas se inscriben y pagan desde tu página. Vibe arma las '
            + 'zonas y la eliminación directa, y cada partido ocupa su cancha en la grilla, así no se pisa '
            + 'con una reserva.',
          'Los jugadores siguen el cuadro y los resultados desde tu página, sin preguntar por WhatsApp a '
            + 'qué hora juegan.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'El resto del club, en el mismo panel',
        items: [
          'Turnos fijos: el grupo de todos los martes se carga una vez y queda reservado cada semana.',
          'Caja por turno: abre con el efectivo del cajón y al cerrar muestra si sobra o falta.',
          'Bar: cada venta descuenta stock y entra en la caja del turno.',
          'Reportes: el día en el dashboard y el mes en Excel, por cancha y por medio de pago.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cuánto cuesta',
        parrafos: [
          'Vibe es gratis para el club: no hay abono ni costo por cancha. Quien reserva online paga un '
            + 'cargo de servicio y lo ve antes de pagar. La comisión de Mercado Pago es aparte y la '
            + 'explicamos en <a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra '
            + 'Mercado Pago por una seña</a>.',
          'Vibe sirve para cualquier deporte: pádel, fútbol, tenis, básquet, vóley, hockey y '
            + 'pickleball. Si tu complejo tiene varios, todo va en la misma cuenta. Lo que sirve para '
            + 'fútbol está en <a href="/guias/software-para-canchas-de-futbol-5">software para canchas '
            + 'de fútbol 5</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Los jugadores tienen que bajarse una app?',
        answer:
          'No. Entran al link de tu club, eligen cancha y horario y pagan la seña. No necesitan app ni '
          + 'cuenta.',
      },
      {
        question: '¿Puedo cargar las reservas que me llegan por WhatsApp?',
        answer:
          'Sí. Con un toque en el horario libre de la grilla se carga la reserva con los datos del cliente, '
          + 'sin cobro, con seña o con el pago completo.',
      },
      {
        question: '¿Sirve si mi club tiene una sola cancha?',
        answer:
          'Sí. Se carga una cancha o las que haya, y cada una tiene sus horarios y sus precios.',
      },
    ],
  },
  {
    slug: 'software-para-canchas-de-futbol-5',
    tutorial: { slug: 'turnos-fijos', texto: 'Cómo crear un turno fijo semanal' },
    title: 'Software de turnos para canchas de fútbol 5: qué tiene que resolver en tu complejo',
    seoTitle: 'Software y sistema de turnos para canchas de fútbol 5',
    metaDescription:
      'Qué tiene que hacer un software para canchas de fútbol 5: turnos fijos, reservas con seña, '
      + 'caja y bar. Y cómo lo resuelve Vibe, gratis.',
    excerpt:
      'Los turnos fijos de cada semana, la seña que asegura el partido y la caja de la noche. Lo que '
      + 'tiene que resolver el sistema de un complejo de fútbol 5.',
    respuesta:
      'Un software para canchas de fútbol 5 tiene que resolver lo que más tiempo lleva. Los turnos fijos '
      + 'de cada semana, que se cargan una vez. Las reservas sueltas, que entran con seña y sin llamadas. '
      + 'Los que no vienen, que quedan anotados. Y la caja del turno con el bar, que cierra sola. Vibe es '
      + 'un sistema de turnos y gestión que hace todo eso en un mismo panel, y es gratis para el complejo: '
      + 'el cargo de servicio lo paga quien reserva online.',
    datePublished: '2026-11-30',
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Turnos fijos, cargados una vez',
        parrafos: [
          'El grupo que juega todos los jueves a las nueve se carga una sola vez. Vibe lo reserva cada '
            + 'semana y la cancha queda tomada en la grilla.',
          'Si un jueves no juegan, se cancela esa fecha sin tocar las demás. Si el grupo se disuelve, el '
            + 'turno fijo termina desde la fecha elegida. Cada fecha se cobra como una reserva más.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Reservas sueltas con seña',
        parrafos: [
          'Tu complejo tiene una página propia con las canchas y los horarios libres. El que quiere '
            + 'jugar elige cancha y hora y paga la seña con Mercado Pago. La reserva queda confirmada sin '
            + 'que haya que contestar un mensaje.',
          'Vibe nunca deja dos reservas en el mismo turno. Y si cancelan dentro del plazo fijado, la '
            + 'seña vuelve sola.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Los que reservan y no vienen',
        parrafos: [
          'La seña filtra al que no piensa ir. Dos horas antes del turno, Vibe le manda un recordatorio '
            + 'al mail que dejó al reservar.',
          'Al terminar cada turno se marca si el grupo vino. La ficha del cliente suma las ausencias, y '
            + 'a quien falta seguido se lo puede bloquear para que no reserve online.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'La caja y el bar de la noche',
        items: [
          'Caja por turno: abre con el efectivo del cajón y al cerrar muestra si sobra o falta.',
          'Bar: cada bebida vendida descuenta stock y entra en la caja del turno.',
          'Aviso de stock bajo en el dashboard, con un mínimo por producto.',
          'Reportes: el mes en Excel por cancha y por medio de pago, para tu contador.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cuánto cuesta',
        parrafos: [
          'Vibe es gratis para el complejo: no hay abono ni costo por cancha. Quien reserva online paga '
            + 'un cargo de servicio y lo ve antes de pagar. La comisión de Mercado Pago es aparte y la '
            + 'explicamos en <a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra '
            + 'Mercado Pago por una seña</a>.',
          'Vibe sirve para cualquier deporte: fútbol, pádel, tenis, básquet, vóley, hockey y '
            + 'pickleball. Si tu complejo tiene varios, todo va en la misma cuenta. Lo que sirve para '
            + 'un club de pádel está en <a href="/guias/software-para-canchas-de-padel">software para '
            + 'canchas de pádel</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Puedo seguir anotando los turnos que me piden por WhatsApp?',
        answer:
          'Sí. Con un toque en el horario libre de la grilla se carga la reserva con los datos del cliente, '
          + 'sin cobro, con seña o con el pago completo.',
      },
      {
        question: '¿Puedo cobrar distinto la cancha de la noche?',
        answer:
          'Sí. Se cargan precios distintos según el día y el horario, y la página muestra el que '
          + 'corresponde.',
      },
      {
        question: '¿Sirve si tengo canchas de distintos tamaños o de césped sintético?',
        answer:
          'Sí. Cada cancha se carga por separado, con su nombre, su superficie, sus horarios y sus '
          + 'precios. La superficie puede ser césped sintético, césped natural u otra.',
      },
    ],
  },
  {
    slug: 'como-cobrar-la-sena-online-y-evitar-ausencias',
    tutorial: { slug: 'conectar-mercado-pago', texto: 'Cómo conectar Mercado Pago y definir la política de cancelación' },
    title: 'Cómo cobrar la seña online y evitar ausencias al turno',
    seoTitle: 'Cobrar la seña online y evitar ausencias',
    metaDescription:
      'Cómo pedir seña online para tus canchas con Mercado Pago, qué hacer con las cancelaciones y '
      + 'cómo bajar los turnos vacíos por ausencias.',
    excerpt:
      'La seña, la regla de cancelación, el recordatorio y la ficha de cada cliente. Lo que hace falta '
      + 'para que un turno reservado sea un turno jugado.',
    respuesta:
      'Para cobrar la seña online hacen falta tres cosas: una página donde el cliente reserve y pague en '
      + 'el mismo paso, una regla de cancelación escrita y una forma de anotar quién no vino. La seña '
      + 'separa al que va a ir del que estaba tanteando. La regla de cancelación decide qué pasa con la '
      + 'plata sin discutir. Y la ficha de cada cliente muestra a quién no conviene darle otro turno. Con '
      + 'Vibe las tres cosas están en el mismo panel y la seña cae directo en tu Mercado Pago.',
    datePublished: '2026-11-30',
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Que la seña se pague al reservar',
        parrafos: [
          'Si la seña se pide por transferencia después de reservar, hay que perseguirla: mandar el '
            + 'alias, esperar el comprobante y confirmar a mano. Y mientras tanto el turno queda tomado sin '
            + 'plata.',
          'Lo que funciona es que reservar y pagar sean el mismo paso. El cliente elige cancha y '
            + 'horario, paga con Mercado Pago y recién ahí el turno queda confirmado. En Vibe el porcentaje '
            + 'de seña se define en la configuración del complejo. Si no hay seña configurada, se cobra el '
            + 'total.',
          'La plata va directo a tu cuenta de Mercado Pago. Vibe no la toca. Lo que cobra Mercado Pago '
            + 'por cada pago está en <a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra '
            + 'Mercado Pago por una seña</a>.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Una regla de cancelación escrita',
        parrafos: [
          'Lo primero es definir hasta cuántas horas antes se puede cancelar con devolución. Si el '
            + 'cliente cancela dentro de ese plazo, Mercado Pago le devuelve la seña solo y no hay que hacer '
            + 'nada. Si cancela después, la seña queda para el complejo.',
          'La regla va escrita donde la gente reserva. Si el cliente la leyó antes de pagar, se discute '
            + 'mucho menos que una que hay que explicar por teléfono.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Recordar el turno antes de que se olviden',
        parrafos: [
          'Muchas ausencias no son mala intención: el cliente se olvidó. Dos horas antes del turno, '
            + 'Vibe le manda un recordatorio automático al mail que dejó al reservar.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Anotar quién no vino',
        parrafos: [
          'Al terminar cada turno se marca si el cliente vino o no se presentó. Cada ausencia queda en '
            + 'su ficha, así se ve quién falta seguido.',
          'A un cliente que falta una y otra vez se lo puede bloquear para que no reserve online. Se lo '
            + 'puede seguir atendiendo por teléfono, pero ya no toma un turno sin avisar.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué porcentaje de seña conviene pedir?',
        answer:
          'Depende de cada complejo y no hay un número que sirva para todos. Lo importante es que la '
          + 'seña pese lo suficiente para que nadie reserve por las dudas. El porcentaje se puede cambiar '
          + 'en cualquier momento desde la configuración.',
      },
      {
        question: '¿Puedo pedir el pago completo en vez de la seña?',
        answer:
          'Sí, con la seña configurada en 100 por ciento. El porcentaje lo define el complejo, no quien '
          + 'reserva, y sin seña configurada también se cobra el total.',
      },
      {
        question: '¿Y si llueve o tengo que cerrar una cancha?',
        answer:
          'La reserva se cancela desde el panel y lo que el cliente pagó con Mercado Pago le vuelve '
          + 'solo. Lo cobrado a mano se devuelve a mano.',
      },
    ],
  },
  {
    slug: 'como-organizar-un-torneo-de-padel',
    tutorial: { slug: 'torneos', texto: 'Cómo armar un torneo con inscripción, zonas y cuadro' },
    title: 'Cómo organizar un torneo de pádel en tu club',
    seoTitle: 'Cómo organizar un torneo de pádel',
    metaDescription:
      'Cómo organizar un torneo de pádel: categorías, cupo, zonas y cuadro, cuántos partidos salen con 8 '
      + 'o 10 parejas, la inscripción y el fixture.',
    excerpt:
      'Categorías, cupo, zonas, cuadro y canchas. Cómo armar un torneo de pádel sin planillas, con las '
      + 'cuentas de partidos para 8 y 10 parejas.',
    respuesta:
      'Para organizar un torneo de pádel, lo primero son las categorías, el cupo de parejas y el precio '
      + 'por pareja. Después viene el formato: zonas y después cuadro, o eliminación directa. Con la '
      + 'inscripción abierta con pago, la pareja que se anota ya está confirmada. Al cerrar, se sortean '
      + 'las zonas y se arma el cuadro. Por último, cada partido tiene su cancha y su resultado. Con Vibe, '
      + 'la inscripción, el sorteo, el cuadro y las canchas quedan en el mismo panel.',
    datePublished: '2026-12-01',
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Categorías, cupo y precio',
        parrafos: [
          'Cada categoría es un torneo aparte dentro del mismo evento: tiene su cupo de parejas, su '
            + 'precio y su formato. Conviene armarlas según el nivel de los jugadores y no abrir más de las '
            + 'que se pueden llenar.',
          'El cupo depende de cuántas canchas hay y de cuántos días dura el torneo. Primero hay que '
            + 'contar los partidos que salen del formato y después ver si entran en las canchas.',
        ],
      },
      {
        tipo: 'tabla',
        heading: 'Cuántos partidos salen con 8 y con 10 parejas',
        intro:
          'Con zonas, cada pareja juega contra todas las de su zona. Una zona de 4 tiene 6 partidos y una '
          + 'de 5 tiene 10. Al cuadro pasan las dos primeras de cada zona.',
        columnas: ['Parejas', 'Zonas', 'Partidos de zona', 'Pasan al cuadro', 'Partidos de cuadro', 'Total'],
        filas: [
          ['8', '2 zonas de 4', '12', '4', '3 (semifinales y final)', '15'],
          ['10', '2 zonas de 5', '20', '4', '3 (semifinales y final)', '23'],
          ['10', '2 zonas de 3 y 1 de 4', '12', '6', '5 (con 2 parejas libres en cuartos)', '17'],
        ],
        nota:
          'Con eliminación directa, 8 parejas juegan 7 partidos en total: cada partido elimina a una '
          + 'pareja hasta que queda la campeona.',
      },
      {
        tipo: 'parrafos',
        heading: 'Inscripción con pago',
        parrafos: [
          'Si la inscripción se paga al anotarse, el cupo se llena con parejas que van a jugar. Una lista '
            + 'de nombres sin pago se cae la semana del torneo.',
          'En Vibe, las parejas se inscriben desde la página de tu club y paga una sola persona por la '
            + 'pareja con Mercado Pago. Cada pareja figura con sus teléfonos y lo que pagó, y el cupo dice '
            + 'cuántas se anotaron.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Sorteo, zonas y cuadro',
        parrafos: [
          'Al cerrar la inscripción llega el sorteo. Vibe arma las zonas y el cuadro con las parejas que '
            + 'pagaron, y las cabezas de serie se pueden ordenar para separar a las mejores.',
          'Cada zona tiene su tabla con partidos jugados, ganados y perdidos, sets y games. Las parejas '
            + 'que clasifican y las que ganan cada partido del cuadro avanzan solas.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'El fixture y el torneo americano',
        parrafos: [
          'El fixture es el orden de los partidos: quién juega contra quién, en qué cancha y a qué hora. '
            + 'Con zonas, cada pareja juega contra todas las de su zona, y el cuadro empieza cuando terminan '
            + 'las zonas. En Vibe cada partido se programa en una cancha y la grilla lo muestra.',
          'El torneo americano es otro formato: los jugadores rotan de compañero, cada uno suma sus '
            + 'propios puntos y se juega en una tarde, sin cuadro. Vibe no arma americanos: sus formatos '
            + 'son zonas y cuadro o eliminación directa.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Las canchas durante el torneo',
        parrafos: [
          'Cada partido programado ocupa su cancha en la grilla de reservas, así no se pisa con un turno '
            + 'que alguien reservó. Los jugadores siguen las posiciones y el cuadro desde tu página, sin '
            + 'preguntarte por WhatsApp a qué hora juegan.',
          'El torneo sirve para pádel y para cualquier deporte que se juegue por parejas. Los formatos en '
            + 'Vibe son zonas y cuadro o eliminación directa.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Cuántas parejas conviene por zona?',
        answer:
          'Zonas de 3 o 4 parejas son las más usadas: cada pareja juega 2 o 3 partidos antes del cuadro. '
          + 'Con zonas de 5 cada pareja juega 4, y el torneo necesita más canchas o más días.',
      },
      {
        question: '¿Puedo cobrar la inscripción online?',
        answer:
          'Sí. La pareja paga al inscribirse con Mercado Pago y la plata cae en tu cuenta. El sorteo usa '
          + 'solo las parejas que pagaron.',
      },
      {
        question: '¿Vibe arma torneos americanos?',
        answer:
          'No. Los formatos de torneo en Vibe son zonas y cuadro o eliminación directa.',
      },
    ],
  },
  {
    slug: 'software-para-canchas-de-tenis',
    tutorial: { slug: 'precios-por-horario', texto: 'Cómo cargar precios distintos según el día y el horario' },
    title: 'Software para canchas de tenis: qué tiene que resolver en tu club',
    seoTitle: 'Software y sistema de turnos para canchas de tenis',
    metaDescription:
      'Qué tiene que hacer un software para un club de tenis: turnos con seña, turnos fijos, '
      + 'precios por horario y caja. Y cómo lo resuelve Vibe, gratis.',
    excerpt:
      'Turnos online con seña, el turno fijo de cada semana, la cancha con luz y la caja del club. Lo '
      + 'que tiene que resolver el sistema de un club de tenis.',
    respuesta:
      'Un software para canchas de tenis tiene que ordenar los turnos de cada cancha. Que los jugadores '
      + 'reserven y paguen la seña sin mandar mensajes. Que el turno fijo de cada semana se cargue una '
      + 'vez. Que la cancha con luz cueste distinto que la de la tarde. Y que la caja cierre sin sumar a '
      + 'mano. Vibe es un sistema de turnos y gestión que hace todo eso en un mismo panel, y es gratis '
      + 'para el club: el cargo de servicio lo paga quien reserva online.',
    datePublished: '2026-12-01',
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Turnos online con seña',
        parrafos: [
          'Tu club tiene una página propia con las canchas y los horarios libres. El jugador elige cancha '
            + 'y hora y paga con Mercado Pago la seña que fija el club, o el total si no hay seña. No necesita '
            + 'bajarse una app ni crearse una cuenta.',
          'Dos jugadores no pueden quedarse con la misma hora: apenas entra una reserva, el turno deja '
            + 'de ofrecerse. Con una cancelación a tiempo, la devolución de la seña es automática.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cada cancha con su superficie y su precio',
        parrafos: [
          'Cada cancha se carga con su superficie, como polvo de ladrillo o cemento, y con o sin luz. '
            + 'Los precios cambian según el día y el horario, así la cancha de la noche puede costar '
            + 'distinto que la de la tarde.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'El resto del club, en el mismo panel',
        items: [
          'Turnos fijos: el turno de todas las semanas se carga una vez y queda reservado.',
          'Torneos por parejas con inscripción, zonas y cuadro.',
          'Caja con apertura y cierre: compara el efectivo contado con el esperado y avisa la diferencia.',
          'Reportes: el día en el dashboard y el mes en Excel, por cancha y por medio de pago.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cuánto cuesta',
        parrafos: [
          'Vibe es gratis para el club: no hay abono ni costo por cancha. Quien reserva online paga un '
            + 'cargo de servicio y lo ve antes de pagar. La comisión de Mercado Pago es aparte y la '
            + 'explicamos en <a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra '
            + 'Mercado Pago por una seña</a>.',
          'Vibe sirve para cualquier deporte. Si tu club también tiene pádel, todo va en la misma cuenta: '
            + 'lo que sirve para pádel está en <a href="/guias/software-para-canchas-de-padel">software '
            + 'para canchas de pádel</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Sirve para un club con canchas de polvo de ladrillo y de cemento?',
        answer:
          'Sí. Cada cancha se carga por separado, con su superficie, sus horarios y sus precios.',
      },
      {
        question: '¿Puedo seguir anotando los turnos que me piden por teléfono?',
        answer:
          'Sí. Las reservas por teléfono o en persona se anotan en la misma grilla, tocando una hora libre. '
          + 'Pueden quedar impagas, señadas o pagas del todo.',
      },
      {
        question: '¿Los jugadores tienen que bajarse una app?',
        answer:
          'No. Entran al link de tu club, eligen cancha y horario y pagan la seña. No necesitan app ni '
          + 'cuenta.',
      },
    ],
  },
  {
    slug: 'vibe-o-playtomic-en-que-se-diferencian',
    comparacion: true,
    tutorial: { slug: 'perfil-del-complejo-y-link-publico', texto: 'Cómo armar el perfil del complejo y compartir tu link' },
    title: 'Vibe o Playtomic: en qué se diferencian para tu club',
    seoTitle: 'Vibe o Playtomic Manager: en qué se diferencian',
    metaDescription:
      'Playtomic Manager es software para clubes de raqueta con planes pagos; Vibe es gratis para el '
      + 'complejo y sirve para cualquier deporte.',
    excerpt:
      'Las dos toman reservas online y arman partidos. Cambian el modelo de cobro, los deportes y dónde '
      + 'reserva tu cliente.',
    respuesta:
      'Las dos toman reservas online, arman partidos abiertos y torneos. La diferencia está en tres '
      + 'cosas. Playtomic Manager es un software para clubes de deportes de raqueta y pádel, con planes '
      + `que se pagan por mes o por año (${PLAYTOMIC_PLANES.join(', ')}), y su página no publica los `
      + 'montos. Vibe es gratis para el complejo y sirve para cualquier deporte, fútbol incluido. Y en '
      + 'Playtomic el jugador reserva a través de su aplicación, mientras que en Vibe reserva desde la '
      + 'página de tu club, sin bajarse nada.',
    datePublished: '2026-12-01',
    fuente: { nombre: 'Playtomic Manager, planes', url: PLAYTOMIC_PRECIOS_FUENTE, nofollow: true },
    bloques: [
      {
        tipo: 'lista',
        heading: 'Lo que hacen las dos',
        intro: 'En esto, elegir una u otra no cambia lo que se puede hacer:',
        items: [
          'Reservas online que no se pisan entre sí',
          'Partidos abiertos para que se completen las canchas',
          'Torneos',
          'Cobro online de las reservas',
          'Reportes de lo facturado',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Quién paga',
        parrafos: [
          `Playtomic Manager tiene cuatro planes: ${PLAYTOMIC_PLANES.join(', ')}. Se pagan por mes o `
            + 'por año, y los más altos suman funciones como punto de venta, membresías y facturas. Su '
            + 'página de precios no muestra los montos.',
          'Vibe no cobra abono. Quien reserva online paga un cargo de servicio y lo ve antes de pagar. '
            + 'La comisión de Mercado Pago la paga el complejo, como con cualquier cobro online: está en '
            + '<a href="/guias/cuanto-cobra-mercadopago-por-una-sena">cuánto cobra Mercado Pago por una '
            + 'seña</a>.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Qué deportes cubre cada una',
        parrafos: [
          'Playtomic se presenta como software para deportes de raqueta y pádel. Vibe sirve para pádel, '
            + 'fútbol, tenis, básquet, vóley, hockey y pickleball, y para complejos que tienen varios '
            + 'deportes en una misma cuenta.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Dónde reserva tu cliente',
        parrafos: [
          'Playtomic tiene una aplicación con una comunidad grande de jugadores, y presenta la reserva y '
            + 'los partidos abiertos a través de esa aplicación. Para un club que quiere aparecer ahí, es un '
            + 'motivo real para elegirla.',
          'En Vibe, tu club tiene su propia página con un link para compartir. El cliente entra, elige '
            + 'cancha y horario y paga la seña con Mercado Pago, sin bajarse una app ni crearse una cuenta. '
            + 'La plata cae directo en tu cuenta de Mercado Pago.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cómo elegir',
        parrafos: [
          'Para un club de pádel o tenis que quiere aparecer en una aplicación con muchos jugadores, '
            + 'Playtomic tiene eso. Si el complejo tiene fútbol u otros deportes, si la idea es no pagar '
            + 'abono, o si los clientes van a reservar desde el propio link del complejo, Vibe encaja mejor.',
          'Según el deporte, conviene mirar <a href="/guias/software-para-canchas-de-padel">el software '
            + 'para clubes de pádel</a> o <a href="/guias/software-para-canchas-de-futbol-5">el software para '
            + 'complejos de fútbol 5</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Cuánto cuesta Playtomic Manager?',
        answer:
          `Su página de precios lista cuatro planes (${PLAYTOMIC_PLANES.join(', ')}) con pago mensual o `
          + 'anual, pero no publica los montos. Vibe es gratis para el complejo.',
      },
      {
        question: '¿Mis clientes tienen que bajarse una app para reservar en Vibe?',
        answer: 'No. Reservan desde el link de tu club, sin app y sin crear una cuenta.',
      },
      {
        question: '¿Vibe sirve para fútbol?',
        answer:
          'Sí. Vibe sirve para fútbol, pádel, tenis, básquet, vóley, hockey y pickleball, todo en una '
          + 'misma cuenta.',
      },
    ],
  },
  {
    slug: 'que-es-una-cancha-abierta-en-padel',
    tutorial: { slug: 'canchas-abiertas', texto: 'Cómo publicar una cancha abierta para que los jugadores se anoten' },
    title: 'Qué es una cancha abierta en pádel y cómo funciona',
    seoTitle: 'Qué es una cancha abierta en pádel',
    metaDescription:
      'Qué significa cancha abierta en pádel: un turno donde los jugadores se anotan de a uno hasta '
      + 'completar la cancha, y cómo la arma un club.',
    excerpt:
      'Un turno donde cada jugador se anota solo y el club completa la cancha. Qué es, para quién sirve '
      + 'y cómo se arma una.',
    respuesta:
      'Una cancha abierta es un turno que el club publica para que se anoten jugadores sueltos, uno por '
      + 'uno, hasta completar la cancha. En pádel se juega de a cuatro: el que no tiene con quién jugar '
      + 'se anota, paga su lugar y el club arma los partidos. Para el jugador es la forma de jugar sin '
      + 'conseguir tres compañeros. Para el club es una forma de llenar un horario que nadie reservó '
      + 'entero.',
    datePublished: '2026-12-01',
    bloques: [
      {
        tipo: 'parrafos',
        heading: 'Para el jugador',
        parrafos: [
          'Cada jugador se anota a un horario, paga su lugar y va. No hace falta tener pareja ni grupo: '
            + 'los compañeros y los rivales son otros jugadores que también se anotaron.',
          'Muchos clubes abren canchas por nivel o por categoría, así el partido queda parejo. Antes de '
            + 'anotarse conviene revisar qué nivel pide el club para ese horario.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Para el club',
        parrafos: [
          'Una cancha abierta sirve para vender horarios que no se reservan enteros. En vez de esperar a '
            + 'que un grupo de cuatro llame, el club publica el horario, define cuántos lugares hay y '
            + 'cuánto cuesta cada uno, y los jugadores completan la cancha.',
          'Funciona mejor con el pago al anotarse: el lugar pagado es un jugador que va a ir, y el '
            + 'cupo se llena con gente que confirmó. Más ideas para los horarios vacíos están en '
            + '<a href="/guias/como-llenar-los-horarios-vacios-de-un-complejo">cómo llenar los '
            + 'horarios vacíos de tu complejo</a>.',
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cómo se arma en Vibe',
        parrafos: [
          'En Vibe una cancha abierta es un evento con horario, canchas, cupo y precio por persona. Las '
            + 'canchas elegidas quedan bloqueadas para otras reservas durante ese horario.',
          'El evento aparece en la página de tu club. Cada jugador se anota con sus datos y paga su '
            + 'lugar con Mercado Pago, y en el detalle está quién se anotó y quién pagó. Si el evento se '
            + 'cancela, las canchas quedan libres y a cada persona que pagó se le devuelve todo.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué diferencia hay entre una cancha abierta y un turno común?',
        answer:
          'Un turno común lo reserva una persona para su grupo. En una cancha abierta cada jugador se '
          + 'anota y paga su propio lugar, y el club completa la cancha.',
      },
      {
        question: '¿Una cancha abierta sirve para principiantes?',
        answer:
          'Depende del club. Muchos abren horarios por nivel, así que conviene buscar uno pensado para '
          + 'principiantes.',
      },
      {
        question: '¿Qué pasa si el club cancela la cancha abierta?',
        answer:
          'En Vibe, si el club cancela el evento, a cada jugador que pagó se le devuelve todo por Mercado '
          + 'Pago.',
      },
    ],
  },
];

/* La fecha sale del contenido de cada guia. `datePublished` queda afuera del
   hash: es fijo, meterlo no cambiaria nada, y dejarlo afuera deja mas claro que
   lo que se mide es lo que la guia DICE. */
export const guias: Guia[] = contenido.map(g => {
  const { datePublished, ...loQueSeMide } = g;
  return { ...g, dateModified: fechaDeContenido(g.slug, loQueSeMide) };
});
guardarFechas();

export const getGuia = (slug: string) => guias.find(g => g.slug === slug);

/** El <title> de la guía: su seoTitle con el sufijo de marca que ya llevan los tutoriales. */
export const guiaTitle = (g: Guia): string => `${g.seoTitle} | Vibe`;

/** Las comparaciones con competidores, menos la que se está leyendo. */
export const comparaciones = (excepto?: string) =>
  guias.filter(g => g.comparacion && g.slug !== excepto);

/** Fecha de la guía más nueva, para el índice. */
export const ULTIMA_ACTUALIZACION = guias
  .map(g => g.dateModified)
  .sort()
  .at(-1) ?? VIGENTE_DESDE;
