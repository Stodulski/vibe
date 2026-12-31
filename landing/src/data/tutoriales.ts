/**
 * Tutoriales = una pantalla del panel, explicada en texto, una URL.
 *
 * No son guías. Una guía contesta algo que se busca ANTES de saber que Vibe
 * existe, y cita fuentes externas. Un tutorial explica una pantalla del panel
 * funcionando, y su fuente es el producto. Van separados para que ninguna de
 * las dos cosas diluya a la otra: mezcladas, las guías dejan de leerse como
 * contenido editorial y los tutoriales dejan de encontrarse.
 *
 * `respuesta` va primero y por el mismo motivo que en las guías: un motor
 * generativo cita unidades que puede extraer enteras. Es el resumen de la
 * pantalla que se explica más abajo, sin depender de ningún otro elemento de
 * la página.
 */
import type { Bloque } from './guias.ts';
import { fechaDeContenido, guardarFechas } from './fecha-de-contenido.ts';

export type TutorialFaq = { question: string; answer: string };

export type Tutorial = {
  slug: string;
  /** H1 de la página. */
  title: string;
  seoTitle: string;
  metaDescription: string;
  /** Lo que muestra esa pantalla, en un párrafo. */
  respuesta: string;
  /** Bajada del índice. */
  excerpt: string;
  datePublished: string;
  /* NO se escribe: sale del hash del contenido, igual que en las guías. */
  dateModified: string;
  bloques: Bloque[];
  faq: TutorialFaq[];
  /** Otros tutoriales que siguen naturalmente a este. */
  relacionados: string[];
  /** La guía que desarrolla el "qué hacer" de lo que este tutorial muestra. */
  guia?: { slug: string; texto: string };
};

const contenido: Omit<Tutorial, 'dateModified'>[] = [
  {
    slug: 'grilla-de-reservas',
    title: 'Cómo ver, cargar y bloquear turnos en la grilla de reservas',
    seoTitle: 'Grilla de reservas para un complejo deportivo | Vibe',
    metaDescription:
      'Todas las canchas del día en una pantalla, cada turno con su seña y lo que falta cobrar, y cómo bloquear '
      + 'un horario desde el panel de Vibe.',
    excerpt: 'Todas las canchas del día en una pantalla, y cada turno con su cliente y su pago.',
    datePublished: '2026-09-16',
    respuesta:
      'La grilla pone todas las canchas del complejo una al lado de la otra, con cada turno en su horario. Al '
      + 'tocar uno aparecen quién reservó, a qué hora, el precio del turno y cuánto pagó de seña. Las flechas '
      + 'mueven la vista día por día y, desde otro día, Ir a hoy la trae de vuelta. Una cancha fuera de servicio se'
      + ' bloquea desde la misma pantalla, y ese turno deja de ofrecerse en la página de reservas.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en la grilla de reservas',
        intro:
          'Entrar a Reservas desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Elegir el día',
            texto:
              'Las flechas pasan al día anterior o al siguiente, y la tira de abajo permite tocar cualquier día '
              + 'de la semana. Desde otro día, Ir a hoy vuelve al actual.',
            imagen: {
              src: '/tutoriales/pasos/grilla-de-reservas/01-elegir-el-dia',
              alt: 'Flechas y fecha arriba de la grilla de reservas, marcadas con el número 1, sobre la tira de días de la semana.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/grilla-de-reservas/zoom-01-elegir-el-dia', width: 471, height: 175 },
            },
          },
          {
            titulo: 'Tocar un turno',
            texto:
              'Cada cancha es una columna y cada turno, un bloque con su horario y el nombre del cliente. Tocarlo'
              + ' abre el detalle.',
            imagen: {
              src: '/tutoriales/pasos/grilla-de-reservas/02-tocar-un-turno',
              alt: 'Turno de 18:30 a 20:00 en la columna de Pádel 1, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/grilla-de-reservas/zoom-02-tocar-un-turno', width: 265, height: 153 },
            },
          },
          {
            titulo: 'Mirar el estado del pago',
            texto:
              'El detalle muestra si la seña está pagada, el precio del turno y cuánto se pagó de seña y por qué '
              + 'medio. Desde ahí también se puede confirmar el pago, marcar que no se presentó o cancelar la '
              + 'reserva.',
            imagen: {
              src: '/tutoriales/pasos/grilla-de-reservas/03-estado-y-pago',
              alt: 'Detalle de una reserva con el estado del pago, el precio y la seña marcados con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/grilla-de-reservas/zoom-03-estado-y-pago', width: 260, height: 208 },
            },
          },
          {
            titulo: 'Tocar Bloquear horario',
            texto:
              'Está arriba a la derecha, al lado de Nueva reserva. Sirve para mantenimiento, un evento '
              + 'privado o una cancha que no se puede usar.',
            imagen: {
              src: '/tutoriales/pasos/grilla-de-reservas/04-bloquear-horario',
              alt: 'Botón Bloquear horario, arriba a la derecha de la grilla, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/grilla-de-reservas/zoom-04-bloquear-horario', width: 260, height: 125 },
            },
          },
          {
            titulo: 'Elegir qué bloquear',
            texto:
              'Elegir la fecha, la cancha y desde qué hora hasta qué hora. El motivo es opcional.',
            imagen: {
              src: '/tutoriales/pasos/grilla-de-reservas/05-datos-del-bloqueo',
              alt: 'Formulario Bloquear horario con fecha, cancha, hora de inicio, hora de fin y motivo, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/grilla-de-reservas/zoom-05-datos-del-bloqueo', width: 469, height: 381 },
            },
          },
          {
            titulo: 'Confirmar el bloqueo',
            texto:
              'Tocar Bloquear horario. Ese horario deja de ofrecerse en la página de reservas. Para sacarlo, '
              + 'tocar el horario bloqueado en la grilla y desbloquearlo.',
            imagen: {
              src: '/tutoriales/pasos/grilla-de-reservas/06-confirmar-bloqueo',
              alt: 'Botón Bloquear horario al pie del formulario, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/grilla-de-reservas/zoom-06-confirmar-bloqueo', width: 260, height: 107 },
            },
          },
          {
            titulo: 'Cargar una reserva por teléfono',
            texto:
              'Tocar Nueva reserva y elegir la fecha, la cancha y el horario, después el cliente y el pago. '
              + 'También sirve tocar un horario libre de la grilla.',
            imagen: {
              src: '/tutoriales/pasos/grilla-de-reservas/07-nueva-reserva',
              alt: 'Botón Nueva reserva, arriba a la derecha de la grilla, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/grilla-de-reservas/zoom-07-nueva-reserva', width: 260, height: 125 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Toda la agenda, en una sola pantalla',
        parrafos: [
          'Suena el teléfono: "¿hay lugar el jueves a las nueve?". La respuesta está aquí, sin hojear nada: qué'
            + ' está tomado y qué queda libre, en la cancha que piden.',
          'Y el cobro también está a la vista. El detalle distingue un turno con la seña pagada de uno '
            + 'reservado por teléfono, así que saber quién debe no exige cruzar la agenda con los pagos.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué pasa cuando bloqueo un horario?',
        answer:
          'Desaparece de la página de reservas y nadie lo puede tomar. Sirve para mantenimiento, un torneo o una '
          + 'cancha inundada. Para sacarlo, hay que tocar el horario bloqueado en la grilla y desbloquearlo.',
      },
      {
        question: '¿Puedo cargar una reserva que me pidieron por teléfono?',
        answer:
          'Sí. Ocupa el turno igual que una online y queda en el historial del cliente. No pasa por Mercado Pago:'
          + ' un pago en ese momento se registra como efectivo, transferencia, débito, crédito o QR.',
      },
      {
        question: '¿Y si dos personas quieren el mismo turno a la vez?',
        answer:
          'Entra una sola. Antes de confirmar, el sistema chequea que el horario siga libre: si las dos '
          + 'llegan casi juntas, la primera queda y la segunda se rechaza. Nunca hay una cancha '
          + 'reservada dos veces.',
      },
      {
        question: '¿Puedo cambiarle la cancha o el horario a una reserva?',
        answer:
          'No desde la misma reserva. En el detalle se puede confirmar el pago, marcar que no se presentó o '
          + 'cancelarla. Para moverla, hay que cancelarla y cargar una nueva.',
      },
      {
        question: 'Si entra una reserva con la grilla abierta, ¿tengo que recargar?',
        answer:
          'No. El panel se actualiza en tiempo real: la reserva nueva o la cancelación aparece sola, '
          + 'sin tocar nada.',
      },
    ],
    guia: {
      slug: 'software-para-canchas-de-futbol-5',
      texto: 'Software de turnos para canchas de fútbol 5',
    },
    relacionados: ['precios-por-horario', 'asistencia-de-cada-turno', 'base-de-clientes', 'turnos-fijos'],
  },
  {
    slug: 'precios-por-horario',
    title: 'Cómo cargar precios distintos según el día y el horario',
    seoTitle: 'Precios por horario y tarifa nocturna en tu cancha | Vibe',
    metaDescription:
      'Precio base por día y una franja nocturna más cara. Cómo cobra Vibe un turno que cruza de una tarifa a la '
      + 'otra, por media hora.',
    excerpt: 'Un precio base por día y, arriba, las franjas que se cobran distinto.',
    datePublished: '2026-09-16',
    respuesta:
      'Cada cancha arranca con un precio base para todo el día. Sobre ese precio se puede abrir cualquier día de '
      + 'la semana y sumar una franja con otro valor: así se carga la tarifa nocturna. El cobro no redondea a la '
      + 'franja donde empieza el turno: cada media hora se cobra a su propia tarifa. Un turno de una hora que '
      + 'arranca a las 17:30, con la noche empezando a las 18:00, se cobra media hora a precio de día y media hora '
      + 'a precio de noche.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Canchas',
        intro:
          'Entrar a Canchas desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Abrir las acciones de la cancha',
            texto:
              'En la fila de la cancha, tocar los tres puntos de la columna Acciones.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/01-mas-acciones',
              alt: 'Botón de tres puntos en la columna Acciones de la cancha Pádel 1, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-01-mas-acciones', width: 260, height: 141 },
            },
          },
          {
            titulo: 'Tocar Precios',
            texto:
              'En el menú que se abre, elegir Precios. Editar es para el nombre, el deporte y el tipo de cancha.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/02-precios',
              alt: 'Menú de la cancha con Editar, Precios y Eliminar, con Precios marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-02-precios', width: 260, height: 131 },
            },
          },
          {
            titulo: 'Cargar el precio de cada día',
            texto:
              'Cada día tiene su precio por hora, que vale para todo el día. Escribirlo en el campo de ese día.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/03-precio-del-dia',
              alt: 'Campo del precio por hora del lunes, marcado con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-03-precio-del-dia', width: 260, height: 169 },
            },
          },
          {
            titulo: 'Copiarlo a toda la semana',
            texto:
              'El botón de al lado aplica ese precio a todos los días. Las franjas ya cargadas quedan como '
              + 'estaban.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/04-aplicar-a-todos',
              alt: 'Botón Aplicar a todos, al lado del precio del lunes, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-04-aplicar-a-todos', width: 260, height: 165 },
            },
          },
          {
            titulo: 'Abrir el día',
            texto:
              'Tocar la flecha a la derecha del día que tiene otro precio en algún horario, por ejemplo el '
              + 'viernes.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/05-abrir-el-dia',
              alt: 'Flecha para abrir las franjas del viernes, marcada con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-05-abrir-el-dia', width: 285, height: 115 },
            },
          },
          {
            titulo: 'Tocar Nuevo precio',
            texto:
              'Se agrega una franja para ese día, debajo del precio de todo el día.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/06-nuevo-precio',
              alt: 'Botón Nuevo precio dentro del viernes, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-06-nuevo-precio', width: 260, height: 101 },
            },
          },
          {
            titulo: 'Elegir el horario de la franja',
            texto:
              'Elegir desde qué hora y hasta qué hora vale. Para la tarifa nocturna, desde las 18:00 hasta el '
              + 'cierre.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/07-horario-de-la-franja',
              alt: 'Horario de la franja del viernes, desde las 18:00 hasta las 23:30, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-07-horario-de-la-franja', width: 309, height: 111 },
            },
          },
          {
            titulo: 'Cargar el precio de la franja',
            texto:
              'Escribir el precio por hora de esa franja. Un turno que la cruza se cobra media hora por media '
              + 'hora.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/08-precio-de-la-franja',
              alt: 'Campo del precio de la franja del viernes, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-08-precio-de-la-franja', width: 260, height: 111 },
            },
          },
          {
            titulo: 'Guardar los precios',
            texto:
              'Tocar Guardar. Quedan los precios de todos los días y sus franjas.',
            imagen: {
              src: '/tutoriales/pasos/precios-por-horario/09-guardar',
              alt: 'Botón Guardar al pie de los precios, marcado con el número 9.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/precios-por-horario/zoom-09-guardar', width: 260, height: 107 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Por qué se cobra media hora por media hora',
        parrafos: [
          'Con la noche más cara, siempre habrá turnos que cruzan el límite. Si el sistema cobrara todo el '
            + 'turno a la tarifa de la hora de inicio, reservar a las 17:30 saldría más barato que a las 18:00 por '
            + 'la misma hora de cancha. Y ese agujero lo encuentra el primer cliente que hace la cuenta.',
          'Cobrar cada media hora a su tarifa cierra el agujero sin que haya que pensarlo. Con el precio de día'
            + ' y el de noche cargados, cualquier duración con cualquier horario de inicio da el número justo.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'Qué más se edita desde Canchas',
        items: [
          'El nombre de la cancha y el deporte que se juega, desde Editar',
          'Si es techada, descubierta o semicubierta',
          'La superficie y la iluminación, que el cliente ve cuando elige dónde jugar',
          'Si la cancha está activa o deja de aparecer en las reservas',
        ],
      },
    ],
    faq: [
      {
        question: '¿Puedo tener un precio distinto para cada día de la semana?',
        answer:
          'Sí. El precio base se carga por día, así que el sábado puede valer distinto que el martes sin tocar el'
          + ' resto. Y cada día admite franjas con su propio valor.',
      },
      {
        question: '¿Cuántas franjas puedo cargar por día?',
        answer:
          'Las que hagan falta. Lo habitual es una, la nocturna, pero si el mediodía tiene otro precio, esa '
          + 'franja también se carga. Lo único que no se puede es superponer dos franjas en el mismo horario.',
      },
      {
        question: '¿Qué pasa si dos personas editan el precio de la misma cancha a la vez?',
        answer:
          'El sistema lo detecta: si alguien ya guardó un cambio en esa cancha, la segunda edición se rechaza con'
          + ' un aviso de que hay una versión más nueva. Hay que volver a cargarla sobre los datos actualizados, '
          + 'sin pisar nada.',
      },
      {
        question: '¿Puedo eliminar una cancha que tiene reservas futuras?',
        answer:
          'No. Mientras tenga una reserva confirmada o pendiente que todavía no pasó, no se puede borrar. Primero'
          + ' esas reservas tienen que completarse o cancelarse, y después se puede eliminar.',
      },
      {
        question: '¿Una cancha techada puede costar distinto que una descubierta a la misma hora?',
        answer:
          'Sí. El precio va por cancha: a las nueve de la noche la techada puede salir más y la '
          + 'descubierta menos, y el que reserva ve el precio de cada una antes de elegir.',
      },
    ],
    relacionados: ['grilla-de-reservas', 'reportes-de-facturacion', 'agregar-y-editar-canchas'],
    guia: {
      slug: 'cuanto-cuesta-un-sistema-de-reservas-para-canchas',
      texto: 'Cuánto cuesta un sistema de reservas para canchas',
    },
  },
  {
    slug: 'base-de-clientes',
    title: 'Cómo buscar un cliente y ver su historial de reservas',
    seoTitle: 'Base de clientes para tu complejo deportivo | Vibe',
    metaDescription:
      'Cada persona que reserva queda guardada con su teléfono, su historial y su asistencia. Sin '
      + 'fichas a mano ni planillas: la base se llena sola.',
    excerpt: 'Cada persona que reserva queda guardada, con su historial y su asistencia.',
    datePublished: '2026-09-16',
    respuesta:
      'La base de clientes no se carga: se llena sola con cada reserva. De cada persona queda el '
      + 'teléfono, cuántas veces reservó, cuántas faltó y su porcentaje de asistencia. El buscador '
      + 'encuentra por nombre o por parte del teléfono, y la ficha de cada cliente muestra sus últimas '
      + 'reservas con la fecha, la cancha y cómo terminó cada una.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Clientes',
        intro:
          'Entrar a Clientes desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Buscar un cliente',
            texto:
              'Escribir el nombre, el apellido o parte del teléfono. La lista muestra solo los que coinciden.',
            imagen: {
              src: '/tutoriales/pasos/base-de-clientes/01-buscar',
              alt: 'Buscador de clientes con un nombre escrito, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/base-de-clientes/zoom-01-buscar', width: 451, height: 159 },
            },
          },
          {
            titulo: 'Mirar sus reservas y su asistencia',
            texto:
              'Cada fila muestra cuántas reservas tiene, cuántas veces no se presentó y su porcentaje de '
              + 'asistencia, en verde, amarillo o rojo según cómo viene.',
            imagen: {
              src: '/tutoriales/pasos/base-de-clientes/02-reservas-y-asistencia',
              alt: 'Columnas Reservas, Ausencias y Asistencia de un cliente, marcadas con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/base-de-clientes/zoom-02-reservas-y-asistencia', width: 484, height: 154 },
            },
          },
          {
            titulo: 'Abrir su ficha',
            texto:
              'Tocar el cliente para abrir su ficha. Arriba están sus reservas, sus ausencias y su asistencia.',
            imagen: {
              src: '/tutoriales/pasos/base-de-clientes/03-ficha',
              alt: 'Ficha de un cliente con sus reservas, ausencias y asistencia, marcadas con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/base-de-clientes/zoom-03-ficha', width: 260, height: 221 },
            },
          },
          {
            titulo: 'Anotar lo que haga falta recordar',
            texto:
              'En Notas va lo que sirva para atenderlo mejor, por ejemplo qué cancha prefiere. Se guarda solo '
              + 'mientras se escribe.',
            imagen: {
              src: '/tutoriales/pasos/base-de-clientes/04-notas',
              alt: 'Campo Notas de la ficha del cliente con una nota escrita, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/base-de-clientes/zoom-04-notas', width: 518, height: 175 },
            },
          },
          {
            titulo: 'Revisar sus últimas reservas',
            texto:
              'Reservas recientes lista sus últimas reservas con la fecha, la cancha y cómo terminó cada una. '
              + 'Tocar una abre su detalle.',
            imagen: {
              src: '/tutoriales/pasos/base-de-clientes/05-reservas-recientes',
              alt: 'Lista de reservas recientes del cliente con el estado de cada una, marcada con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/base-de-clientes/zoom-05-reservas-recientes', width: 518, height: 229 },
            },
          },
          {
            titulo: 'Escribirle, llamarlo o bloquearlo',
            texto:
              'El menú de los tres puntos, arriba de la ficha, tiene WhatsApp, Llamar y Bloquear. Un cliente '
              + 'bloqueado no puede volver a reservar online en el complejo.',
            imagen: {
              src: '/tutoriales/pasos/base-de-clientes/06-acciones',
              alt: 'Menú de la ficha con WhatsApp, Llamar y Bloquear, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/base-de-clientes/zoom-06-acciones', width: 260, height: 195 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Para qué sirve la asistencia',
        parrafos: [
          'Es el dato que decide a quién pedirle seña y a quién no. El que viene hace dos años y nunca faltó no'
            + ' necesita el mismo trato que el que reservó tres veces y vino una. Sin el dato, esa decisión se toma'
            + ' de memoria, y la memoria falla justo con el que menos conviene.',
          'También sirve al revés: saber a quién avisarle primero cuando se libera un buen horario, o a la hora'
            + ' de llenar un martes flojo.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Cómo marco que un cliente no se presentó?',
        answer:
          'Desde el turno, en la grilla: abrir el detalle y tocar No se presentó. Esa marca suma una ausencia en '
          + 'su ficha y baja su asistencia, así que el dato vale tanto como la constancia con que se carga.',
      },
      {
        question: '¿Le tengo que pedir el mail al cliente?',
        answer:
          'No es obligatorio: con el nombre y el teléfono alcanza para reservar. Si deja el mail, le llegan'
          + ' ahí la confirmación y el recordatorio del turno.',
      },
      {
        question: '¿Puedo editar a mano los datos de un cliente?',
        answer:
          'Solo las notas y el bloqueo. El nombre, el teléfono y el mail salen de sus reservas y no se escriben '
          + 'desde la ficha. Lo que sí se puede sumar son notas propias, por ejemplo que prefiere cierta cancha o '
          + 'cierto horario.',
      },
      {
        question: '¿La asistencia cuenta las reservas telefónicas o solo las pagadas online?',
        answer:
          'Cuenta todas. El porcentaje sale de las reservas del cliente que no se cancelaron y de las veces que '
          + 'se marcó No se presentó, sea que haya pagado online o que la reserva se haya cargado por teléfono.',
      },
    ],
    relacionados: ['grilla-de-reservas', 'asistencia-de-cada-turno', 'panel-de-control', 'bloquear-un-cliente'],
  },
  {
    slug: 'panel-de-control',
    title: 'Cómo leer el panel: facturación, ocupación y próximas reservas',
    seoTitle: 'Panel de control para un complejo deportivo | Vibe',
    metaDescription:
      'La facturación de hoy, las reservas, la ocupación y el mapa de horas muertas: qué se ve apenas se entra al'
      + ' panel de Vibe, con la caja incluida.',
    excerpt: 'Cuánto se facturó, cuántas reservas hay y qué canchas están vacías, apenas se entra.',
    datePublished: '2026-09-16',
    respuesta:
      'Al entrar al panel aparecen lo facturado en el día, la cantidad de reservas y el porcentaje de ocupación '
      + 'de las canchas. Arriba está el link público de reservas, listo para copiar. Más abajo están el gráfico de '
      + 'ingresos, por semana o por mes, los clientes que más reservan y el mapa de ocupación por horario, que es '
      + 'donde aparecen las horas que quedan vacías.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en el panel',
        intro:
          'Es la pantalla que aparece al entrar a Vibe, y se puede volver en cualquier momento desde Dashboard en'
          + ' el menú de la izquierda. El número marcado en cada captura es el del paso. Al tocar la captura se ve '
          + 'la pantalla completa.',
        pasos: [
          {
            titulo: 'Copiar el link de reservas',
            texto:
              'Arriba de todo está el link de la página de reservas. Tocar Copiar enlace y pegarlo en Instagram o'
              + ' en WhatsApp.',
            imagen: {
              src: '/tutoriales/pasos/panel-de-control/01-link-de-reservas',
              alt: 'Link de la página de reservas con el botón Copiar enlace, marcados con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/panel-de-control/zoom-01-link-de-reservas', width: 423, height: 103 },
            },
          },
          {
            titulo: 'Mirar lo facturado hoy',
            texto:
              'Ingresos de hoy suma lo que entró en el día, separado en turnos, bar y otros.',
            imagen: {
              src: '/tutoriales/pasos/panel-de-control/02-ingresos-de-hoy',
              alt: 'Ingresos de hoy con el total del día y su detalle, marcados con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/panel-de-control/zoom-02-ingresos-de-hoy', width: 369, height: 143 },
            },
          },
          {
            titulo: 'Mirar las reservas y la ocupación',
            texto:
              'Debajo aparecen las reservas de hoy, cómo vienen contra ayer y qué parte de las canchas está '
              + 'ocupada.',
            imagen: {
              src: '/tutoriales/pasos/panel-de-control/03-reservas-y-ocupacion',
              alt: 'Reservas de hoy y ocupación de las canchas, marcadas con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/panel-de-control/zoom-03-reservas-y-ocupacion', width: 260, height: 201 },
            },
          },
          {
            titulo: 'Revisar las próximas reservas',
            texto:
              'A la derecha están los turnos que siguen hoy, en orden. Tocar uno muestra el detalle; Ver todas '
              + 'lleva a la grilla.',
            imagen: {
              src: '/tutoriales/pasos/panel-de-control/04-proximas-reservas',
              alt: 'Lista Próximas reservas del panel, marcada con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/panel-de-control/zoom-04-proximas-reservas', width: 385, height: 185 },
            },
          },
          {
            titulo: 'Elegir semana o mes',
            texto:
              'En Tendencias, el gráfico de ingresos muestra los últimos 7 días con Semana y los últimos 30 con'
              + ' Mes.',
            imagen: {
              src: '/tutoriales/pasos/panel-de-control/05-semana-o-mes',
              alt: 'Botones Semana y Mes del gráfico de ingresos, marcados con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/panel-de-control/zoom-05-semana-o-mes', width: 260, height: 137 },
            },
          },
          {
            titulo: 'Mirar los clientes fieles',
            texto:
              'En Clientes están los diez que más reservaron en los últimos 30 días, con cuántas reservas hizo '
              + 'cada uno.',
            imagen: {
              src: '/tutoriales/pasos/panel-de-control/06-clientes-que-mas-reservan',
              alt: 'Lista de los clientes que más reservaron en los últimos 30 días, marcada con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/panel-de-control/zoom-06-clientes-que-mas-reservan', width: 481, height: 223 },
            },
          },
          {
            titulo: 'Buscar las horas vacías',
            texto:
              'El mapa de ocupación por horario cruza cada hora con cada día de la semana: cuanto más intenso el '
              + 'color, más ocupada está esa hora. Arriba aparecen el promedio y el horario pico.',
            imagen: {
              src: '/tutoriales/pasos/panel-de-control/07-ocupacion-por-horario',
              alt: 'Título del mapa de ocupación por horario con el promedio y el pico, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/panel-de-control/zoom-07-ocupacion-por-horario', width: 378, height: 235 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'El mapa de ocupación es el que más se mira',
        parrafos: [
          'Lo facturado hoy dice cómo fue el día. El mapa de ocupación dice dónde está la plata que todavía no '
            + 'se cobró: qué horarios quedan vacíos semana tras semana, que no es lo mismo que un día flojo suelto.',
          'Un complejo lleno los viernes a la noche y vacío los martes a las tres de la tarde no tiene un '
            + 'problema de demanda: tiene un problema de franja. El mapa lo muestra sin llevar la cuenta a mano.',
        ],
      },
    ],
    faq: [
      {
        question: '¿El link de reservas es siempre el mismo?',
        answer:
          'Sí, no cambia. Conviene dejarlo fijo en la bio de Instagram y en el estado de WhatsApp: una vez '
          + 'publicado en varios lados, lo mejor es que no se rompa.',
      },
      {
        question: '¿Puedo ver los ingresos de un mes anterior?',
        answer:
          'El gráfico del panel muestra la tendencia reciente. Para el detalle de un mes cerrado, con '
          + 'el desglose por método de pago y por cancha, está la pantalla de reportes.',
      },
      {
        question: '¿Cuántos clientes muestra el ranking de los que más reservan?',
        answer:
          'Los diez que más reservaron en los últimos 30 días. Con menos de diez clientes activos en ese período,'
          + ' los lugares que sobran quedan vacíos en vez de llenarse con cualquiera.',
      },
      {
        question: '¿La vista semanal muestra los últimos 7 días corridos?',
        answer:
          'Sí. La semanal suma los últimos 7 días contando hoy, y la mensual los últimos 30: las dos '
          + 'son una ventana móvil, no el calendario del mes.',
      },
      {
        question: '¿La ocupación cuenta las canchas que desactivé?',
        answer:
          'No. Se calcula solo sobre las canchas activas, así que desactivar una en mantenimiento no baja el '
          + 'porcentaje por horas que de entrada no estaban a la venta.',
      },
      {
        question: '¿El panel muestra la caja?',
        answer:
          'No. La caja tiene su propia pantalla, Caja, en el menú de la izquierda. El panel sí avisa cuando algún'
          + ' producto quedó con stock bajo, con un acceso a productos.',
      },
    ],
    relacionados: ['reportes-de-facturacion', 'base-de-clientes', 'perfil-del-complejo-y-link-publico'],
    guia: {
      slug: 'como-llenar-los-horarios-vacios-de-un-complejo',
      texto: 'Cómo llenar los horarios vacíos de un complejo',
    },
  },
  {
    slug: 'reportes-de-facturacion',
    title: 'Cómo ver la facturación del mes y descargarla en Excel',
    seoTitle: 'Reporte de facturación mensual de tu complejo | Vibe',
    metaDescription:
      'El mes cerrado solo: comparado con el anterior, abierto por método de pago y por cancha, y en '
      + 'Excel para el contador, con la caja incluida.',
    excerpt: 'El cierre del mes armado solo, comparado con el anterior y listo para el contador.',
    datePublished: '2026-09-16',
    respuesta:
      'El reporte se arma mes a mes y se compara siempre contra el mes anterior. Muestra cuánto entró por cada '
      + 'método de pago (Mercado Pago y los que se registran en el mostrador), con los reembolsos ya descontados, '
      + 'así que el número en pantalla es el neto. También se abre cancha por cancha, para ver cuáles facturan y '
      + 'cuáles casi no se usan. Todo eso se baja en Excel.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Reportes',
        intro:
          'Entrar a Reportes desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Elegir el mes y el año',
            texto:
              'Arriba de todo se eligen el mes y el año a consultar. Sirve igual para el mes en curso que para '
              + 'uno que ya cerró.',
            imagen: {
              src: '/tutoriales/pasos/reportes-de-facturacion/01-mes-y-anio',
              alt: 'Selectores de Mes y Año arriba del reporte, marcados con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/reportes-de-facturacion/zoom-01-mes-y-anio', width: 369, height: 149 },
            },
          },
          {
            titulo: 'Mirar el neto del mes',
            texto:
              'Es lo que entró en el mes con los reembolsos ya restados. Al lado se ve si subió o bajó contra el '
              + 'mes anterior, y abajo, el neto de ese mes.',
            imagen: {
              src: '/tutoriales/pasos/reportes-de-facturacion/02-neto-del-mes',
              alt: 'Neto del mes con su comparación contra el mes anterior, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/reportes-de-facturacion/zoom-02-neto-del-mes', width: 283, height: 153 },
            },
          },
          {
            titulo: 'Revisar cada método de pago',
            texto:
              'La tabla abre el mes por método: cuántos pagos hubo, el total, lo reembolsado y el neto de cada '
              + 'uno, con la suma de todos en la última fila.',
            imagen: {
              src: '/tutoriales/pasos/reportes-de-facturacion/03-por-metodo',
              alt: 'Tabla del reporte por método de pago con cantidad, total, reembolsado y neto, marcada con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/reportes-de-facturacion/zoom-03-por-metodo', width: 498, height: 358 },
            },
          },
          {
            titulo: 'Mirar cuánto dejó cada cancha',
            texto:
              'En Por cancha está el neto de cada una y cuántos pagos tuvo en el mes.',
            imagen: {
              src: '/tutoriales/pasos/reportes-de-facturacion/04-por-cancha',
              alt: 'Sección Por cancha con el neto y la cantidad de pagos de cada cancha, marcada con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/reportes-de-facturacion/zoom-04-por-cancha', width: 439, height: 358 },
            },
          },
          {
            titulo: 'Descargar el Excel',
            texto:
              'Descargar Excel baja el mes elegido en un archivo con dos hojas: Pagos, con cada pago del período,'
              + ' y Resumen, por método y por cancha. Es el archivo para el contador.',
            imagen: {
              src: '/tutoriales/pasos/reportes-de-facturacion/05-descargar-excel',
              alt: 'Botón Descargar Excel al lado de los selectores de mes y año, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/reportes-de-facturacion/zoom-05-descargar-excel', width: 260, height: 129 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'El desglose por cancha dice qué arreglar',
        parrafos: [
          'El total del mes no dice qué hacer. El desglose por cancha, sí: una cancha que factura la mitad que '
            + 'las demás está marcando un precio mal puesto, un horario mal cargado o algo para arreglar en la '
            + 'cancha misma.',
          'Cruzado con el mapa de ocupación del panel, separa los dos casos que se confunden siempre: la '
            + 'cancha que se usa poco y la que se usa mucho pero barata.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué formato tiene la exportación?',
        answer:
          'Un Excel con dos hojas: los pagos del período y un resumen por método y por cancha. Si ese mes hubo '
          + 'movimientos en la caja, el resumen suma una sección con las ventas por método y los movimientos por '
          + 'categoría. Se abre igual en Google Sheets.',
      },
      {
        question: '¿Los reembolsos ya están descontados?',
        answer:
          'Sí. El neto que muestra el reporte ya tiene los reembolsos restados: no hace falta hacer la cuenta '
            + 'aparte.',
      },
      {
        question: '¿Veo cuánto facturó cada cancha por separado?',
        answer:
          'Sí. En pantalla aparecen el neto y la cantidad de pagos de cada cancha. En el Excel, el resumen por '
          + 'cancha suma además lo cobrado y lo reembolsado de cada una.',
      },
      {
        question: '¿Hay un límite de pagos por exportación?',
        answer:
          'Sí, hay un tope de filas. Si el mes elegido tiene más pagos que ese tope, el panel avisa que el '
          + 'período tiene demasiados pagos para exportar.',
      },
      {
        question: '¿Puedo exportar un mes que ya pasó?',
        answer:
          'Sí. El mes y el año se eligen en los mismos selectores, así que sirve igual para el mes en curso que '
          + 'para uno cerrado hace tiempo.',
      },
    ],
    relacionados: ['panel-de-control', 'precios-por-horario'],
    guia: {
      slug: 'cuanto-cobra-mercadopago-por-una-sena',
      texto: 'Cuánto cobra Mercado Pago por una seña',
    },
  },
  {
    slug: 'configuracion-del-complejo',
    title: 'Cómo configurar los horarios, la seña y la cancelación del complejo',
    seoTitle: 'Cómo configurar horarios y seña de tu complejo | Vibe',
    metaDescription:
      'Los datos del complejo, hasta qué hora se reserva cada día, cuánta seña se pide y el estado de Mercado '
      + 'Pago: todo se define en una sola pantalla.',
    excerpt: 'Los datos del complejo, los horarios de atención y cuánta seña se pide.',
    datePublished: '2026-09-16',
    respuesta:
      'En Configuración se cargan el nombre, la dirección y el teléfono del complejo, el porcentaje de seña que '
      + 'se pide al reservar online y hasta cuántas horas antes se puede cancelar sin cargo. Los horarios de '
      + 'atención se definen día por día: fuera de esa franja, la página no ofrece turnos. La pestaña Cobros '
      + 'muestra si Mercado Pago está conectado y cuánto cobra según el plazo de acreditación elegido.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Configuración',
        intro:
          'El número marcado en cada captura es el del paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Entrar a Configuración',
            texto:
              'En el menú de la izquierda, tocar Configuración. Se abre en la pestaña General.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/01-configuracion',
              alt: 'Opción Configuración del menú de la izquierda, marcada con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-01-configuracion', width: 260, height: 103 },
            },
          },
          {
            titulo: 'Revisar los datos del complejo',
            texto:
              'En General van el nombre, la descripción, la dirección y el teléfono. La URL pública es la última '
              + 'parte del link de la página de reservas.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/02-url-publica',
              alt: 'Campo URL pública de la pestaña General, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-02-url-publica', width: 391, height: 133 },
            },
          },
          {
            titulo: 'Elegir el porcentaje de seña',
            texto:
              'Es la parte del turno que se cobra al reservar online.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/03-porcentaje-de-sena',
              alt: 'Campo Porcentaje de seña, marcado con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-03-porcentaje-de-sena', width: 281, height: 133 },
            },
          },
          {
            titulo: 'Definir las horas de cancelación',
            texto:
              'Son las horas antes del turno hasta las que se puede cancelar sin cargo.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/04-horas-de-cancelacion',
              alt: 'Campo Horas de cancelación, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-04-horas-de-cancelacion', width: 292, height: 133 },
            },
          },
          {
            titulo: 'Guardar los cambios',
            texto:
              'Al final de General, tocar Guardar cambios.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/05-guardar-cambios',
              alt: 'Botón Guardar cambios al final de la pestaña General, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-05-guardar-cambios', width: 291, height: 111 },
            },
          },
          {
            titulo: 'Abrir Horarios',
            texto:
              'En la columna de pestañas, tocar Horarios.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/06-horarios',
              alt: 'Pestaña Horarios de Configuración, marcada con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-06-horarios', width: 279, height: 119 },
            },
          },
          {
            titulo: 'Elegir la apertura y el cierre de cada día',
            texto:
              'Cada día tiene su hora de apertura y de cierre. Si un día el complejo no abre, marcar Cerrado. '
              + 'Después, tocar Guardar.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/07-horario-del-dia',
              alt: 'Horario del sábado, de las 08:00 a las 23:30, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-07-horario-del-dia', width: 437, height: 111 },
            },
          },
          {
            titulo: 'Mirar el estado de Mercado Pago',
            texto:
              'La pestaña Cobros muestra si la cuenta de Mercado Pago está conectada. Conectada, la seña se cobra'
              + ' al reservar y entra directo a la cuenta.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/08-cobros',
              alt: 'Estado Mercado Pago conectado en la pestaña Cobros, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-08-cobros', width: 260, height: 143 },
            },
          },
          {
            titulo: 'Revisar el plazo de acreditación',
            texto:
              'Debajo aparece lo que cobra Mercado Pago en cada plazo de acreditación. Para cambiar el plazo, '
              + 'tocar Cómo cambiar el plazo de acreditación.',
            imagen: {
              src: '/tutoriales/pasos/configuracion-del-complejo/09-plazo-de-acreditacion',
              alt: 'Enlace Cómo cambiar el plazo de acreditación, debajo de los costos de Mercado Pago, marcado con el número 9.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/configuracion-del-complejo/zoom-09-plazo-de-acreditacion', width: 380, height: 86 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'La seña es la decisión que más pesa',
        parrafos: [
          'El porcentaje de seña es lo único de esta pantalla que es una decisión propia y no un dato copiado. '
            + 'Una seña baja hace fácil reservar, y también faltar. Una seña alta filtra al que no va a ir, y '
            + 'también a alguno que sí iba.',
          'Conviene revisarlo contra las ausencias y el porcentaje de asistencia que muestra la base de '
            + 'clientes, en lugar de dejarlo donde quedó el primer día.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué pasa si no conecto Mercado Pago?',
        answer:
          'El complejo funciona igual y se pueden cargar reservas, pero la seña no se cobra online. Conectarlo es'
          + ' lo que hace que el cliente pague al reservar y que la plata entre directo a la cuenta.',
      },
      {
        question: '¿Puedo tener otro horario los fines de semana?',
        answer:
          'Sí, los horarios se definen día por día. El sábado puede abrir y cerrar a otra hora que el lunes, y la'
          + ' página respeta cada uno.',
      },
      {
        question: '¿Qué rango tiene la ventana de cancelación?',
        answer:
          'De 1 a 168 horas, o sea hasta una semana antes del turno. No se puede dejar en cero: sería '
          + 'reembolsar siempre, sin ninguna ventana real.',
      },
      {
        question: '¿Puedo cobrar la cancha completa como seña?',
        answer:
          'Sí. El porcentaje va de cero a cien: para cobrar la cancha completa por adelantado, se pone cien y '
          + 'listo.',
      },
      {
        question: 'Si cambio el porcentaje de seña, ¿cambian las reservas que ya están cargadas?',
        answer:
          'No. Cada reserva guarda la seña que correspondía el día que se cargó, así que el cambio '
          + 'solo toca las reservas nuevas.',
      },
    ],
    relacionados: ['precios-por-horario', 'plazo-de-acreditacion-mercado-pago', 'cancelar-una-reserva-y-devolver', 'conectar-mercado-pago', 'perfil-del-complejo-y-link-publico'],
    guia: {
      slug: 'cuanto-cobra-mercadopago-por-una-sena',
      texto: 'Cuánto cobra Mercado Pago por una seña',
    },
  },
  {
    /* Steps checked on 2026-11-16 against the owner's own captures of the Mercado Pago
       panel and https://www.mercadopago.com.ar/ayuda/33399 ("Los costos varían de
       acuerdo a [...] El plazo que definas para recibir tu dinero"). No rate is
       written here: the captures show Mercado Pago's own figures, the copy never does. */
    slug: 'plazo-de-acreditacion-mercado-pago',
    title: 'Cómo cambiar el plazo de acreditación de Mercado Pago',
    seoTitle: 'Cómo cambiar el plazo de acreditación de Mercado Pago | Vibe',
    metaDescription:
      'Paso a paso para elegir cuándo queda disponible la plata de cada cobro con Mercado Pago, y qué cambia en '
      + 'el costo según el plazo.',
    excerpt: 'Cuándo queda disponible la plata de cada seña, y cómo cambiarlo en la cuenta de Mercado Pago.',
    datePublished: '2026-11-16',
    respuesta:
      'El plazo de acreditación es cuánto tarda en quedar disponible la plata de cada cobro con Mercado Pago. Se '
      + 'cambia en la cuenta de Mercado Pago, no en Vibe: en Costos y cuotas se entra a Checkout, después a Por '
      + 'cobro y a Configurar costos por cobro, se elige el plazo y se toca Guardar. Mercado Pago cobra según el '
      + 'plazo elegido: cuanto antes llega la plata, más alto es su costo por cobro. Las señas de las reservas se '
      + 'cobran con Checkout, así que este es el plazo que les aplica.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en la cuenta de Mercado Pago',
        intro:
          'Entrar a Mercado Pago desde la computadora, con la cuenta conectada a Vibe. El número marcado en cada '
          + 'captura es el del paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Entrar a Costos y cuotas',
            texto: 'En el menú de la izquierda, dentro de Negocio, tocar Costos y cuotas.',
            imagen: {
              src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/01-costos-y-cuotas',
              alt: 'Menú de la izquierda de Mercado Pago, sección Negocio, con Costos y cuotas marcado con el número 1.',
              width: 1898,
              height: 862,
              recorte: { src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/zoom-01-costos-y-cuotas', width: 244, height: 292 },
            },
          },
          {
            titulo: 'Elegir la pestaña Checkout',
            texto: 'Arriba de la pantalla, entre las formas de cobrar, tocar Checkout.',
            imagen: {
              src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/02-checkout-por-cobro',
              alt: 'Pestañas de Costos y cuotas en Mercado Pago, con Checkout marcada con el número 2.',
              width: 1907,
              height: 860,
              recorte: { src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/zoom-02-checkout', width: 400, height: 80 },
            },
          },
          {
            titulo: 'Quedarse en Por cobro',
            texto:
              'Por cobro es la opción que ya viene elegida. Debajo aparece lo que cobra Mercado Pago con el plazo'
              + ' actual.',
            imagen: {
              src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/02-checkout-por-cobro',
              alt: 'Opción Por cobro de Checkout, marcada con el número 3, al lado de Por ofrecer cuotas.',
              width: 1907,
              height: 860,
              recorte: { src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/zoom-03-por-cobro', width: 400, height: 119 },
            },
          },
          {
            titulo: 'Tocar Configurar costos por cobro',
            texto: 'Está al final de la lista de costos de Checkout.',
            imagen: {
              src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/02-checkout-por-cobro',
              alt: 'Botón Configurar costos por cobro, marcado con el número 4, al final de la lista de costos.',
              width: 1907,
              height: 860,
              recorte: { src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/zoom-04-configurar-costos', width: 420, height: 98 },
            },
          },
          {
            titulo: 'Elegir el plazo',
            texto:
              'En Dinero disponible en, elegir cuándo tiene que llegar la plata de cada cobro: al instante o unos'
              + ' días después. Cada opción muestra su costo.',
            imagen: {
              src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/03-elegir-plazo',
              alt: 'Opciones de Dinero disponible en, al instante, 10 y 35 días, marcadas con el número 5.',
              width: 1908,
              height: 859,
              recorte: { src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/zoom-05-plazo', width: 519, height: 315 },
            },
          },
          {
            titulo: 'Guardar el cambio',
            texto: 'Tocar Guardar. El plazo elegido queda guardado.',
            imagen: {
              src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/03-elegir-plazo',
              alt: 'Botón Guardar, marcado con el número 6, al lado de Cancelar.',
              width: 1908,
              height: 859,
              recorte: { src: '/tutoriales/pasos/plazo-de-acreditacion-mercado-pago/zoom-06-guardar', width: 334, height: 102 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Antes o más barato',
        parrafos: [
          'Mercado Pago cobra según el plazo elegido. Cuanto antes llega la plata, más alto es su costo por '
            + 'cobro. Esperar unos días deja más de cada seña.',
          'El costo también depende de la provincia del domicilio y no incluye IVA ni retenciones. La tabla '
            + 'vigente está en la <a href="https://www.mercadopago.com.ar/ayuda/33399" rel="noopener">ayuda de '
            + 'Mercado Pago</a>, y en Vibe aparece en Configuración, en la pestaña Cobros.',
        ],
      },
    ],
    faq: [
      {
        question: '¿El plazo se cambia desde Vibe?',
        answer:
          'No. El plazo es una opción de la cuenta de Mercado Pago, así que se cambia allá. En Vibe, en '
          + 'Configuración y en la pestaña Cobros, aparecen lo que cobra Mercado Pago en cada plazo y un enlace a '
          + 'este tutorial.',
      },
      {
        question: '¿Qué plazo me conviene?',
        answer:
          'Depende de cuándo haga falta la plata. Si se usa en el día a día del complejo, al instante la deja '
          + 'disponible enseguida. Si se puede esperar, un plazo más largo deja más de cada seña.',
      },
      {
        question: '¿Cuánto cobra Mercado Pago en cada plazo?',
        answer:
          'Depende del plazo y de la provincia del domicilio. La tabla vigente, con la fuente de Mercado Pago, '
          + 'está en la guía sobre cuánto cobra Mercado Pago por una seña.',
      },
    ],
    relacionados: ['configuracion-del-complejo', 'reportes-de-facturacion', 'conectar-mercado-pago'],
    guia: {
      slug: 'cuanto-cobra-mercadopago-por-una-sena',
      texto: 'Cuánto cobra Mercado Pago por una seña',
    },
  },
  {
    slug: 'abrir-y-cerrar-la-caja',
    title: 'Cómo abrir y cerrar la caja y hacer el arqueo',
    seoTitle: 'Cómo abrir, cerrar y hacer el arqueo de caja | Vibe',
    metaDescription:
      'La caja se abre con el efectivo del cajón. Al cerrar, se carga lo contado y se ve si sobra o falta, sin '
      + 'sacar la cuenta a mano.',
    excerpt: 'Abrir con el efectivo del cajón; al cerrar, Vibe ya hizo la cuenta.',
    datePublished: '2026-09-24',
    respuesta:
      'La caja se abre cargando el efectivo con el que arranca el turno. Mientras está abierta, muestra en '
      + 'cualquier momento el efectivo esperado: lo que debería haber en el cajón según lo que entró y salió. Al '
      + 'cerrar, se cuenta el efectivo real y se carga; Vibe lo compara contra lo esperado y muestra la diferencia,'
      + ' sobrante o faltante: ese es el arqueo de caja. Una caja cerrada no se puede reabrir ni editar: es el '
      + 'corte del turno.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Caja',
        intro:
          'Se entra desde Caja en el menú de la izquierda, en la pestaña Resumen. El número marcado en cada '
          + 'captura es el del paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Tocar Abrir caja',
            texto:
              'Con la caja cerrada, la pestaña Resumen muestra el botón Abrir caja. Se toca al empezar el turno.',
            imagen: {
              src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/01-abrir-caja',
              alt: 'Botón Abrir caja de la pantalla Caja, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/zoom-01-abrir-caja', width: 356, height: 195 },
            },
          },
          {
            titulo: 'Cargar el efectivo del cajón',
            texto:
              'En Monto inicial va el efectivo con el que arranca el turno. La nota es opcional. Tocar Abrir caja'
              + ' para confirmar.',
            imagen: {
              src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/02-monto-inicial',
              alt: 'Campo Monto inicial del formulario para abrir la caja, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/zoom-02-monto-inicial', width: 481, height: 273 },
            },
          },
          {
            titulo: 'Mirar el efectivo esperado',
            texto:
              'Con la caja abierta, arriba aparece el efectivo esperado: lo que debería haber en el cajón. Debajo'
              + ' está la cuenta, con el efectivo inicial, los cobros de reservas y lo que entró y salió en '
              + 'efectivo.',
            imagen: {
              src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/03-efectivo-esperado',
              alt: 'Efectivo esperado de la caja abierta, marcado con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/zoom-03-efectivo-esperado', width: 260, height: 145 },
            },
          },
          {
            titulo: 'Tocar Cerrar caja',
            texto:
              'Al terminar el turno, tocar Cerrar caja, al lado de los botones Ingreso y Egreso.',
            imagen: {
              src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/04-cerrar-caja',
              alt: 'Botón Cerrar caja, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/zoom-04-cerrar-caja', width: 338, height: 137 },
            },
          },
          {
            titulo: 'Cargar lo contado',
            texto:
              'Contar el cajón y cargar el total en Efectivo contado. Vibe muestra al momento la diferencia '
              + 'contra el esperado: sobrante, faltante o sin diferencia. Tocar Cerrar caja para confirmar.',
            imagen: {
              src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/05-efectivo-contado',
              alt: 'Efectivo esperado, efectivo contado y diferencia al cerrar la caja, marcados con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/zoom-05-efectivo-contado', width: 469, height: 353 },
            },
          },
          {
            titulo: 'Revisar el historial',
            texto:
              'Cada caja cerrada queda en Historial de cajas, con su horario, el efectivo esperado, el contado y '
              + 'la diferencia. Tocar una abre su detalle.',
            imagen: {
              src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/06-historial-de-cajas',
              alt: 'Historial de cajas con un cierre y su faltante, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/abrir-y-cerrar-la-caja/zoom-06-historial-de-cajas', width: 520, height: 200 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'La cuenta que se arma sola durante el turno',
        parrafos: [
          'El efectivo esperado se arma solo durante el turno: cada cobro en efectivo, cada venta y cada '
            + 'ingreso o egreso cargado va sumando en tiempo real.',
          'Al cerrar, solo queda contar el cajón y comparar contra ese número. Cualquier diferencia aparece en '
            + 'el momento, con el detalle del turno completo a la vista.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Puedo tener dos cajas abiertas a la vez?',
        answer:
          'No. Un complejo tiene una sola caja abierta por vez. Hay que cerrar la de un turno antes de abrir la '
          + 'del siguiente.',
      },
      {
        question: '¿Qué pasa si me equivoco al contar el efectivo?',
        answer:
          'Una vez cerrada la caja con ese conteo, no se puede reabrir ni editar: la diferencia queda registrada '
          + 'así. Por eso conviene contar dos veces antes de tocar Cerrar caja.',
      },
      {
        question: '¿Los cobros con tarjeta o QR también entran al efectivo esperado?',
        answer:
          'No, solo el efectivo. Los demás métodos se muestran a modo informativo en el resumen del turno, pero '
          + 'no forman parte de lo que se cuenta en el cajón.',
      },
      {
        question: '¿Necesito la caja abierta para cobrar una reserva?',
        answer:
          'No. Una reserva se puede cobrar con la caja cerrada, pero un cobro en efectivo suma al esperado solo '
          + 'si entra con la caja abierta. Vender productos o reponer stock sí necesita la caja abierta.',
      },
      {
        question: '¿Puedo ver las cajas de turnos anteriores?',
        answer:
          'Sí. El historial guarda cada cierre, con la fecha, el efectivo esperado y el contado de ese '
          + 'turno.',
      },
    ],
    relacionados: ['ingresos-egresos-y-anulaciones', 'panel-de-control'],
  },
  {
    slug: 'ingresos-egresos-y-anulaciones',
    title: 'Cómo cargar un ingreso o un egreso en la caja y anularlo',
    seoTitle: 'Ingresos y egresos de caja en tu complejo | Vibe',
    metaDescription:
      'Cargar lo que entra o sale de la caja por categoría, desde clases hasta el alquiler del local, y anular un'
      + ' movimiento sin perder el historial.',
    excerpt: 'Todo lo que entra o sale de la caja, por categoría, con su anulación si hace falta.',
    datePublished: '2026-09-24',
    respuesta:
      'Con la caja abierta, un ingreso o un egreso se carga con su categoría (clases, torneos, alquiler del '
      + 'local, sueldos, insumos, entre otras), el método y el monto. Cada uno queda en el historial del turno. Un '
      + 'movimiento mal cargado no se borra: se anula, y Vibe registra un movimiento contrario por el mismo monto, '
      + 'así el historial completo queda a la vista.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Caja',
        intro:
          'Se hace desde Caja, en la pestaña Resumen, con la caja abierta. El número marcado en cada captura es '
          + 'el del paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Elegir Ingreso o Egreso',
            texto:
              'Debajo del efectivo esperado están los botones Ingreso y Egreso. El cobro de una clase es un '
              + 'ingreso; el pago de un arreglo, un egreso.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/01-ingreso-o-egreso',
              alt: 'Botones Ingreso y Egreso de la caja, marcados con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-01-ingreso-o-egreso', width: 307, height: 147 },
            },
          },
          {
            titulo: 'Elegir la categoría',
            texto:
              'Categoría indica de qué se trata: clases, torneos o cuotas en un ingreso; sueldos, insumos o '
              + 'mantenimiento en un egreso, entre otras.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/02-categoria',
              alt: 'Campo Categoría de un egreso con Mantenimiento elegido, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-02-categoria', width: 481, height: 243 },
            },
          },
          {
            titulo: 'Cargar el monto y una nota',
            texto:
              'Método viene en efectivo y se puede cambiar si el pago fue de otra forma. Después va el monto. La '
              + 'nota es opcional y aclara lo que la categoría no dice.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/03-monto-y-nota',
              alt: 'Campos Monto y Nota de un egreso, marcados con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-03-monto-y-nota', width: 481, height: 225 },
            },
          },
          {
            titulo: 'Registrarlo',
            texto:
              'Tocar Egreso, o Ingreso en el caso de un ingreso, para guardarlo.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/04-registrar',
              alt: 'Botón Egreso del formulario, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-04-registrar', width: 355, height: 123 },
            },
          },
          {
            titulo: 'Encontrarlo en Movimientos',
            texto:
              'El movimiento aparece en la lista Movimientos del turno, con su categoría, el método, la hora y '
              + 'la nota. Si es en efectivo, ya suma al efectivo esperado.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/05-movimiento-en-la-lista',
              alt: 'Un ingreso por clases en la lista de movimientos, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-05-movimiento-en-la-lista', width: 310, height: 188 },
            },
          },
          {
            titulo: 'Tocar Anular ante un error',
            texto:
              'Un movimiento cargado mal no se borra: debajo de su monto está Anular.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/06-anular',
              alt: 'Monto de un egreso con el botón Anular, marcados con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-06-anular', width: 333, height: 123 },
            },
          },
          {
            titulo: 'Confirmar la anulación',
            texto:
              'Vibe registra un movimiento inverso por el mismo monto. La nota admite el motivo. Tocar Anular '
              + 'para confirmar.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/07-confirmar-anulacion',
              alt: 'Aviso de la anulación y su nota, marcados con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-07-confirmar-anulacion', width: 509, height: 284 },
            },
          },
          {
            titulo: 'Mirar el movimiento anulado',
            texto:
              'El original queda en la lista, tachado y con la marca Anulado, junto a la hora de la anulación y'
              + ' su motivo. Ya no suma al efectivo esperado.',
            imagen: {
              src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/08-movimiento-anulado',
              alt: 'Egreso anulado en la lista de movimientos, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/ingresos-egresos-y-anulaciones/zoom-08-movimiento-anulado', width: 298, height: 184 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Categorías, no un cajón de "otros"',
        parrafos: [
          'Cada movimiento se carga con su categoría propia (clases, sueldos, insumos y las demás), así que '
            + 'enseguida se sabe cuánto entró por cada una.',
          'El desglose por categoría de la caja y del reporte del mes sale solo, sin tener que releer '
            + 'cada nota.',
        ],
      },
      {
        tipo: 'lista',
        heading: 'Categorías disponibles',
        items: [
          'Ingresos: clases, torneos, eventos, cuotas y abonos, publicidad y sponsors, aporte o cambio, y otros ingresos',
          'Egresos: insumos, sueldos, servicios, mantenimiento, limpieza, retiro, alquiler del local, impuestos, honorarios, marketing, comisiones bancarias, y otros egresos',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué pasa cuando anulo un movimiento?',
        answer:
          'Se registra un movimiento contrario por el mismo monto, no se borra nada. El original y su '
          + 'anulación quedan los dos en el historial.',
      },
      {
        question: '¿Puedo anular una venta o un cobro de reserva desde aquí?',
        answer:
          'Las ventas no se anulan desde aquí: se anulan en Vender, en Ventas de esta caja, y así también vuelve '
          + 'el stock. Los cobros de reservas no aparecen en esta lista de movimientos.',
      },
      {
        question: '¿Necesito la caja abierta para cargar un ingreso o un egreso?',
        answer:
          'Sí. Los movimientos manuales pertenecen a un turno de caja abierto, igual que las ventas.',
      },
      {
        question: '¿Puedo agregar una nota a un movimiento?',
        answer:
          'Sí, es opcional. Sirve para aclarar algo que la categoría sola no cuenta, por ejemplo a quién '
          + 'se le pagó un servicio.',
      },
      {
        question: '¿Los ingresos y egresos manuales entran al efectivo esperado de la caja?',
        answer:
          'Los registrados en efectivo, sí. Los que se cargan con otro método se muestran igual en el historial, '
          + 'pero no suman al efectivo del cajón.',
      },
    ],
    relacionados: ['abrir-y-cerrar-la-caja', 'reportes-de-facturacion'],
  },
  {
    slug: 'vender-desde-el-mostrador',
    title: 'Cómo vender productos desde el mostrador',
    seoTitle: 'Vender productos desde el mostrador | Vibe',
    metaDescription:
      'Al tocar un producto se suma al carrito; después se elige el método y se cobra. La venta descuenta el '
      + 'stock y entra sola a la caja del turno.',
    excerpt: 'Tocar un producto, elegir el método, cobrar. El stock se descuenta solo.',
    datePublished: '2026-09-24',
    respuesta:
      'La pantalla de vender muestra el catálogo en tarjetas: cada toque en un producto suma una unidad al '
      + 'carrito. Desde el mismo carrito se suman o restan unidades, se elige el método de cobro y se cobra. La '
      + 'venta descuenta el stock de cada producto y registra un ingreso en la caja del turno, en el mismo paso. '
      + 'Vender por encima del stock disponible está permitido, con un aviso.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Vender',
        intro:
          'Se hace desde Caja, en la pestaña Vender, con la caja abierta. El número marcado en cada captura es el'
          + ' del paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Buscar el producto',
            texto:
              'Arriba del catálogo se puede escribir el nombre del producto o tocar una categoría para ver solo esa.',
            imagen: {
              src: '/tutoriales/pasos/vender-desde-el-mostrador/01-buscar-o-filtrar',
              alt: 'Buscador y categorías del catálogo, marcados con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/vender-desde-el-mostrador/zoom-01-buscar-o-filtrar', width: 520, height: 150 },
            },
          },
          {
            titulo: 'Tocar el producto',
            texto:
              'Cada toque suma una unidad al carrito, y la tarjeta muestra cuántas lleva.',
            imagen: {
              src: '/tutoriales/pasos/vender-desde-el-mostrador/02-tocar-un-producto',
              alt: 'Tarjeta del producto Agua 500 ml con una unidad en el carrito, marcada con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/vender-desde-el-mostrador/zoom-02-tocar-un-producto', width: 294, height: 137 },
            },
          },
          {
            titulo: 'Revisar el carrito',
            texto:
              'A la derecha está el carrito. En cada línea se suman o restan unidades, y la cruz la quita entera.',
            imagen: {
              src: '/tutoriales/pasos/vender-desde-el-mostrador/03-carrito',
              alt: 'Líneas del carrito con sus cantidades, marcadas con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/vender-desde-el-mostrador/zoom-03-carrito', width: 405, height: 303 },
            },
          },
          {
            titulo: 'Elegir el método',
            texto:
              'Debajo del total se elige cómo fue el pago. El botón de al lado agrega una nota a la venta.',
            imagen: {
              src: '/tutoriales/pasos/vender-desde-el-mostrador/04-metodo',
              alt: 'Total del carrito y selector de método, marcados con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/vender-desde-el-mostrador/zoom-04-metodo', width: 429, height: 157 },
            },
          },
          {
            titulo: 'Cobrar',
            texto:
              'Tocar Cobrar, que ya muestra el total. La venta descuenta el stock y entra a la caja del turno en '
              + 'el mismo paso.',
            imagen: {
              src: '/tutoriales/pasos/vender-desde-el-mostrador/05-cobrar',
              alt: 'Botón Cobrar con el total, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/vender-desde-el-mostrador/zoom-05-cobrar', width: 381, height: 137 },
            },
          },
          {
            titulo: 'Mirar la confirmación',
            texto:
              'Vibe muestra el total cobrado, el método y lo vendido. Si algún producto quedó sin stock '
              + 'suficiente, también lo avisa ahí.',
            imagen: {
              src: '/tutoriales/pasos/vender-desde-el-mostrador/06-venta-registrada',
              alt: 'Total cobrado y método de la venta registrada, marcados con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/vender-desde-el-mostrador/zoom-06-venta-registrada', width: 505, height: 223 },
            },
          },
          {
            titulo: 'Anular una venta si hace falta',
            texto:
              'Debajo del catálogo, en Ventas de esta caja, cada venta tiene Anular. El stock vuelve y el '
              + 'ingreso de esa venta se anula.',
            imagen: {
              src: '/tutoriales/pasos/vender-desde-el-mostrador/07-anular-una-venta',
              alt: 'Una venta de esta caja con el botón Anular, marcada con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/vender-desde-el-mostrador/zoom-07-anular-una-venta', width: 420, height: 130 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'El sábado sin gaseosas, resuelto antes de que pase',
        parrafos: [
          'Cada venta hace las tres cosas en el mismo toque: cobra, descuenta el stock y entra a la caja '
            + 'del turno.',
          'Así el producto, el stock y la caja quedan sincronizados al momento, sin un paso aparte que dependa '
            + 'de la memoria.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Puedo vender un producto sin stock?',
        answer:
          'Sí, queda permitido igual, pero el carrito avisa que no hay stock suficiente antes de '
          + 'cobrar.',
      },
      {
        question: '¿Qué pasa si anulo una venta?',
        answer:
          'El stock vendido se restaura y el ingreso de esa venta se anula. Queda marcada como anulada en '
          + 'el historial del turno, no desaparece. Una venta que incluye el saldo de un turno no se puede '
          + 'anular.',
      },
      {
        question: '¿Necesito la caja abierta para vender?',
        answer:
          'Sí. Vender requiere un turno de caja abierto, porque cada venta registra su ingreso ahí.',
      },
      {
        question: '¿Puedo cobrar una venta con Mercado Pago?',
        answer:
          'No desde aquí: Vibe registra el cobro en efectivo, transferencia, débito, crédito o QR ya recibido en '
          + 'el mostrador, no procesa el pago con tarjeta.',
      },
      {
        question: '¿Puedo cobrar el saldo de un turno desde Vender?',
        answer:
          'Sí. Arriba del catálogo están los turnos de hoy con saldo pendiente: al tocar uno se suma al carrito, '
          + 'junto con los productos que se lleven.',
      },
    ],
    relacionados: ['productos-y-stock', 'abrir-y-cerrar-la-caja'],
  },
  {
    slug: 'productos-y-stock',
    title: 'Cómo cargar productos y controlar el stock',
    seoTitle: 'Productos y control de stock en tu complejo | Vibe',
    metaDescription:
      'Cada producto con su precio y, si hace falta, su stock. Un aviso solo cuando queda poco, y la reposición '
      + 'entra a la caja como cualquier gasto.',
    excerpt: 'Cada producto con su precio y su stock, con aviso cuando queda poco.',
    datePublished: '2026-09-24',
    respuesta:
      'Cada producto se carga con su nombre, categoría y precio. El control de stock es opcional: un servicio '
      + 'como el alquiler de una paleta no lo necesita, y queda marcado sin control de stock. Los que sí lo '
      + 'controlan tienen un aviso de stock bajo: cuando el stock llega a ese número, aparece marcado en la lista '
      + 'de productos y en el panel de control. Reponer stock carga la cantidad y el costo total, y ese gasto entra'
      + ' a la caja del turno abierto.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Productos',
        intro:
          'Se hace desde Caja, en la pestaña Productos. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Tocar Nuevo producto',
            texto:
              'Arriba a la derecha de Productos está el botón Nuevo producto.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/01-nuevo-producto',
              alt: 'Botón Nuevo producto, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-01-nuevo-producto', width: 344, height: 135 },
            },
          },
          {
            titulo: 'Cargar nombre, categoría y precio',
            texto:
              'Escribir el nombre y la categoría, o tocar una de las sugeridas. Después, cargar el precio de venta.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/02-nombre-categoria-precio',
              alt: 'Campos Nombre, Categoría y Precio de un producto nuevo, marcados con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-02-nombre-categoria-precio', width: 481, height: 377 },
            },
          },
          {
            titulo: 'Elegir si controla stock',
            texto:
              'Con Controlar stock prendido, Vibe lleva la cuenta de las unidades, y Avisar con stock bajo en '
              + 'define cuándo llega el aviso. Para un servicio, como el alquiler de una paleta, se apaga. Tocar '
              + 'Guardar.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/03-controlar-stock',
              alt: 'Interruptor Controlar stock y aviso de stock bajo, marcados con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-03-controlar-stock', width: 481, height: 189 },
            },
          },
          {
            titulo: 'Mirar el aviso de stock bajo',
            texto:
              'Cuando el stock llega al número del aviso, el producto aparece con la marca Stock bajo, en la '
              + 'lista y en su detalle. El panel de control también avisa.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/04-stock-bajo',
              alt: 'Producto Grip con la marca Stock bajo, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-04-stock-bajo', width: 260, height: 227 },
            },
          },
          {
            titulo: 'Elegir Reponer',
            texto:
              'En la fila del producto, tocar los tres puntos y elegir Reponer. Un producto nuevo arranca sin '
              + 'unidades y se cargan al reponer.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/05-reponer',
              alt: 'Opción Reponer del menú de un producto, marcada con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-05-reponer', width: 287, height: 161 },
            },
          },
          {
            titulo: 'Cargar la cantidad y el costo',
            texto:
              'Cargar las unidades que entraron y el total pagado, elegir el método y confirmar. El costo entra '
              + 'como egreso a la caja del turno, por eso reponer necesita la caja abierta.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/06-cantidad-y-costo',
              alt: 'Campos Cantidad y Costo total de la reposición, marcados con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-06-cantidad-y-costo', width: 481, height: 223 },
            },
          },
          {
            titulo: 'Ajustar después de contar',
            texto:
              'Si el conteo no coincide, elegir Ajustar en el mismo menú. Al cargar la cantidad contada aparece '
              + 'la diferencia y se elige el motivo, como rotura o vencimiento. No mueve plata de la caja.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/07-ajustar',
              alt: 'Cantidad contada, diferencia y motivo del ajuste de stock, marcados con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-07-ajustar', width: 481, height: 259 },
            },
          },
          {
            titulo: 'Desactivar lo que ya no se vende',
            texto:
              'Desactivar, en el mismo menú, saca el producto de Vender sin borrar su historial. Queda en '
              + 'Inactivos y se puede reactivar en cualquier momento.',
            imagen: {
              src: '/tutoriales/pasos/productos-y-stock/08-desactivar',
              alt: 'Opción Desactivar del menú de un producto, marcada con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/productos-y-stock/zoom-08-desactivar', width: 287, height: 121 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'El stock que se entera solo, no cuando ya faltó',
        parrafos: [
          'Enterarse de que no quedan pelotas cuando un cliente ya las está pidiendo es tarde. El aviso de '
            + 'stock bajo lo dice antes, mientras todavía hay margen para reponer.',
          'Y como la reposición se carga con su costo, ese gasto queda en la caja del turno igual que '
            + 'cualquier otro egreso: no hace falta anotarlo dos veces.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Todos los productos necesitan control de stock?',
        answer:
          'No. Un servicio como el alquiler de una paleta puede quedar sin control de stock, y se vende '
          + 'igual desde Vender.',
      },
      {
        question: '¿Necesito la caja abierta para reponer stock?',
        answer:
          'Sí, porque el costo de la reposición sale de la caja y se registra como un egreso del turno '
          + 'abierto.',
      },
      {
        question: '¿Puedo sacar el control de stock a un producto que ya lo tenía?',
        answer:
          'Solo si su stock está en cero. Si todavía tiene stock cargado, primero hay que ajustarlo a cero y '
          + 'después apagar Controlar stock.',
      },
      {
        question: '¿Qué diferencia hay entre reponer y ajustar?',
        answer:
          'Reponer es una compra: suma stock y su costo entra a la caja. Ajustar corrige el número sin '
          + 'plata de por medio, por ejemplo tras un conteo físico o una rotura.',
      },
      {
        question: '¿Puedo desactivar un producto sin borrar sus ventas anteriores?',
        answer:
          'Sí. Desactivarlo lo saca de Vender, pero su historial de stock y sus ventas ya registradas '
          + 'quedan igual.',
      },
    ],
    relacionados: ['vender-desde-el-mostrador', 'panel-de-control'],
  },
  {
    slug: 'cobrar-una-reserva-en-el-mostrador',
    title: 'Cómo cobrar una reserva en el mostrador',
    seoTitle: 'Cómo cobrar una reserva en el mostrador | Vibe',
    metaDescription:
      'Un turno con saldo pendiente se cobra igual desde el panel: con el método real, queda registrado sin pasar'
      + ' por Mercado Pago.',
    excerpt: 'Un turno sin cobrar se cobra igual desde el panel, con el método que se use en el momento.',
    datePublished: '2026-09-24',
    respuesta:
      'No todos los clientes pagan online: un turno cargado por teléfono, o uno al que todavía le falta el resto '
      + 'después de la seña, se cobra desde el mismo detalle de la reserva. Hay que tocar Confirmar pago, elegir el'
      + ' método real (efectivo, transferencia, débito, crédito o QR / billetera) y confirmar. El cobro queda '
      + 'registrado sin que Mercado Pago intervenga.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, desde la grilla de reservas',
        intro:
          'Entrar a Reservas desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Abrir el turno',
            texto:
              'En la grilla, tocar el turno a cobrar para abrir su detalle.',
            imagen: {
              src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/01-abrir-el-turno',
              alt: 'Turno de 18:30 a 20:00 en la columna de Pádel 1, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/zoom-01-abrir-el-turno', width: 265, height: 153 },
            },
          },
          {
            titulo: 'Tocar Confirmar pago',
            texto:
              'Está abajo a la derecha del detalle y aparece mientras al turno le falta cobrar algo.',
            imagen: {
              src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/02-confirmar-pago',
              alt: 'Botón Confirmar pago abajo del detalle de la reserva, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/zoom-02-confirmar-pago', width: 264, height: 107 },
            },
          },
          {
            titulo: 'Mirar el saldo restante',
            texto:
              'Si el cliente ya pagó la seña, la ventana se llama Confirmar pago restante y muestra solo lo que '
              + 'falta. La seña no se vuelve a cobrar.',
            imagen: {
              src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/03-saldo-restante',
              alt: 'Saldo restante de la reserva en la ventana Confirmar pago restante, marcado con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/zoom-03-saldo-restante', width: 469, height: 141 },
            },
          },
          {
            titulo: 'Si no pagó nada, elegir el tipo de cobro',
            texto:
              'En un turno sin seña paga, la ventana permite elegir entre Pago completo y Seña. Para cobrar solo '
              + 'la seña, hay que cargar su monto.',
            imagen: {
              src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/04-tipo-de-cobro',
              alt: 'Selector Tipo de cobro con Pago completo elegido, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/zoom-04-tipo-de-cobro', width: 481, height: 147 },
            },
          },
          {
            titulo: 'Elegir el método',
            texto:
              'Efectivo, transferencia, débito, crédito o QR / billetera: el que haya usado el cliente en el '
              + 'momento.',
            imagen: {
              src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/05-metodo',
              alt: 'Lista de métodos de pago abierta en la ventana de cobro, marcada con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/zoom-05-metodo', width: 490, height: 294 },
            },
          },
          {
            titulo: 'Confirmar el pago',
            texto:
              'Tocar Confirmar pago. Si fue en efectivo, el cobro suma al efectivo esperado de la caja.',
            imagen: {
              src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/06-confirmar',
              alt: 'Botón Confirmar pago de la ventana de cobro, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/zoom-06-confirmar', width: 304, height: 115 },
            },
          },
          {
            titulo: 'Revisar el estado del pago',
            texto:
              'Al abrir de nuevo el turno, el estado del pago dice Pago completo.',
            imagen: {
              src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/07-pago-completo',
              alt: 'Estado del pago Pago completo en el detalle de la reserva, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cobrar-una-reserva-en-el-mostrador/zoom-07-pago-completo', width: 260, height: 119 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Lo que no pasó por Mercado Pago, igual queda registrado',
        parrafos: [
          'La reserva tomada por teléfono, o el resto de una seña que se paga en cancha, no tienen por qué '
            + 'quedar afuera de los números solo porque no pasaron por un link de pago.',
          'Al confirmar el pago desde el mismo turno, ese cobro entra a la facturación y al reporte del mes '
            + 'exactamente igual que uno pagado online.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Este cobro pasa por Mercado Pago?',
        answer:
          'No. Confirmar pago registra un cobro hecho en el mostrador. Mercado Pago solo interviene en lo que el '
          + 'cliente paga online al reservar.',
      },
      {
        question: '¿Puedo cobrar solo la seña y dejar el resto pendiente?',
        answer:
          'Sí, si el turno no tenía nada pagado: en Tipo de cobro se elige Seña y se carga el monto. El resto '
          + 'queda pendiente y se cobra después con el mismo botón.',
      },
      {
        question: '¿Este cobro entra a la caja del turno?',
        answer:
          'Si fue en efectivo, sí: suma al efectivo esperado. Con otro método no suma al efectivo, y la caja lo '
          + 'muestra aparte, en los cobros de reservas por otros medios.',
      },
      {
        question: '¿Qué pasa si el cliente ya había pagado la seña online?',
        answer:
          'En ese caso, Confirmar pago pide solo el resto: la seña ya cobrada por Mercado Pago no se vuelve a '
          + 'pedir.',
      },
      {
        question: '¿Puedo cobrar el saldo desde la caja, junto con lo que consumió?',
        answer:
          'Sí. En Vender, arriba del catálogo, aparecen los turnos de hoy con saldo pendiente. Al tocar uno se '
          + 'suma al carrito con los productos y se cobra todo junto.',
      },
    ],
    relacionados: ['grilla-de-reservas', 'abrir-y-cerrar-la-caja', 'vender-desde-el-mostrador'],
  },
  {
    slug: 'asistencia-de-cada-turno',
    title: 'Cómo marcar la asistencia de cada turno',
    seoTitle: 'Asistencia de cada turno en tu complejo | Vibe',
    metaDescription:
      'Cuando termina un turno se marca si el cliente se presentó o no, y esa marca arma sola las ausencias y la '
      + 'asistencia de cada cliente en Vibe.',
    excerpt: 'Al terminar cada turno se marca si el cliente vino, y su ficha suma las ausencias sola.',
    datePublished: '2026-11-16',
    respuesta:
      'Cuando pasa el horario de una reserva, su detalle dice Turno finalizado. Ahí se marca Se presentó o No se '
      + 'presentó. Cada No se presentó suma una ausencia a la ficha del cliente y baja su porcentaje de asistencia,'
      + ' visible en la lista de Clientes y en su ficha, donde además figura cómo terminó cada una de sus últimas '
      + 'reservas.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, de la grilla a la ficha del cliente',
        intro:
          'El recorrido empieza en Reservas y termina en Clientes, los dos en el menú de la izquierda. El número '
          + 'marcado en cada captura es el del paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Tocar un turno que ya terminó',
            texto:
              'En la grilla, buscar un turno cuyo horario ya pasó y tocarlo para abrir su detalle.',
            imagen: {
              src: '/tutoriales/pasos/asistencia-de-cada-turno/01-turno-finalizado',
              alt: 'Turno de 17:00 a 18:30 en la columna de Pádel 4, ya terminado, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/asistencia-de-cada-turno/zoom-01-turno-finalizado', width: 264, height: 152 },
            },
          },
          {
            titulo: 'Revisar el estado',
            texto:
              'En Estado de la reserva dice Turno finalizado: el horario ya pasó y todavía no está marcado si el '
              + 'cliente vino.',
            imagen: {
              src: '/tutoriales/pasos/asistencia-de-cada-turno/02-estado-de-la-reserva',
              alt: 'Estado de la reserva Turno finalizado en el detalle, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/asistencia-de-cada-turno/zoom-02-estado-de-la-reserva', width: 260, height: 119 },
            },
          },
          {
            titulo: 'Marcar si vino',
            texto:
              'Abajo del detalle están Se presentó y No se presentó. Se presentó aparece cuando termina el '
              + 'horario. No se presentó también está antes, mientras la reserva sigue confirmada.',
            imagen: {
              src: '/tutoriales/pasos/asistencia-de-cada-turno/03-marcar-asistencia',
              alt: 'Botones No se presentó y Se presentó abajo del detalle de la reserva, marcados con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/asistencia-de-cada-turno/zoom-03-marcar-asistencia', width: 333, height: 101 },
            },
          },
          {
            titulo: 'Mirar las ausencias en Clientes',
            texto:
              'En la lista de Clientes, Ausencias cuenta las veces que cada uno no se presentó, y Asistencia '
              + 'muestra qué parte de sus reservas cumplió, en verde, amarillo o rojo.',
            imagen: {
              src: '/tutoriales/pasos/asistencia-de-cada-turno/04-ausencias-y-asistencia',
              alt: 'Columnas Ausencias y Asistencia de un cliente en la lista de Clientes, marcadas con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/asistencia-de-cada-turno/zoom-04-ausencias-y-asistencia', width: 365, height: 154 },
            },
          },
          {
            titulo: 'Abrir la ficha del cliente',
            texto:
              'Tocar el cliente: arriba de su ficha están sus ausencias y su asistencia.',
            imagen: {
              src: '/tutoriales/pasos/asistencia-de-cada-turno/05-ficha-del-cliente',
              alt: 'Ausencias y Asistencia en la ficha de un cliente, marcadas con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/asistencia-de-cada-turno/zoom-05-ficha-del-cliente', width: 260, height: 171 },
            },
          },
          {
            titulo: 'Revisar turno por turno',
            texto:
              'Reservas recientes muestra cómo terminó cada una: Se presentó, No se presentó o Turno finalizado '
              + 'si quedó sin marcar.',
            imagen: {
              src: '/tutoriales/pasos/asistencia-de-cada-turno/06-turno-por-turno',
              alt: 'Reservas recientes del cliente con Se presentó y No se presentó, marcadas con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/asistencia-de-cada-turno/zoom-06-turno-por-turno', width: 518, height: 229 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Qué cambia con cada marca',
        parrafos: [
          'No se presentó suma una ausencia en la ficha del cliente y baja su porcentaje de asistencia. Ese'
            + ' turno ya no se cobra desde el detalle, y lo que el cliente pagó de seña queda cobrado.',
          'Se presentó deja el turno registrado como cumplido, y así aparece en la ficha del cliente. Con el '
            + 'tiempo, la asistencia muestra quién cumple siempre y a quién conviene pedirle seña.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Tengo que marcar la asistencia de todos los turnos?',
        answer:
          'No es obligatorio. Un turno sin marcar queda como Turno finalizado y no cuenta como ausencia. Lo'
          + ' que baja la asistencia de un cliente es marcar No se presentó.',
      },
      {
        question: '¿Puedo cambiar la marca si me equivoqué?',
        answer:
          'Una marca Se presentó todavía se puede cambiar a No se presentó desde el mismo detalle. Un No se '
          + 'presentó, en cambio, ya no se cambia.',
      },
      {
        question: '¿Dónde veo cuántos turnos se pierden por ausencias?',
        answer:
          'En el Dashboard, la tarjeta Clientes muestra Ausencias: qué parte de los turnos terminados de '
          + 'los últimos 30 días se marcó como No se presentó.',
      },
      {
        question: '¿Puedo cobrar un turno marcado como No se presentó?',
        answer:
          'No. Confirmar pago deja de aparecer en ese turno, y lo que el cliente ya pagó de seña queda '
          + 'cobrado.',
      },
    ],
    relacionados: ['grilla-de-reservas', 'base-de-clientes', 'panel-de-control'],
    guia: {
      slug: 'como-llenar-los-horarios-vacios-de-un-complejo',
      texto: 'Cómo llenar los horarios vacíos de un complejo',
    },
  },
  {
    slug: 'cancelar-una-reserva-y-devolver',
    title: 'Cómo cancelar una reserva y devolver lo que pagó',
    seoTitle: 'Cancelar una reserva y devolver la seña | Vibe',
    metaDescription:
      'Cómo cancelar una reserva en Vibe, qué pasa con la seña pagada con Mercado Pago o cobrada a mano,'
      + ' y cuándo cancela el cliente.',
    excerpt: 'Al cancelar un turno, lo pagado con Mercado Pago vuelve solo. Lo cobrado a mano lo devuelve el complejo.',
    datePublished: '2026-11-16',
    respuesta:
      'Para cancelar: abrir la reserva en la grilla, tocar Cancelar reserva y confirmar. Si la cancelación la '
      + 'hace el complejo, lo que el cliente pagó con Mercado Pago se le devuelve solo, al mismo medio con que '
      + 'pagó, y la reserva pasa a Reembolsado. Lo cobrado en el mostrador aparece como Monto a devolver: se '
      + 'entrega en mano y se marca como realizado. El cliente también puede cancelar desde el link de su reserva, '
      + 'y recupera lo que pagó si cancela dentro de las horas de cancelación configuradas.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, de la grilla a la devolución',
        intro:
          'El recorrido empieza en Reservas, sigue en Clientes y termina en Configuración, los tres en el menú de'
          + ' la izquierda. El número marcado en cada captura es el del paso. Al tocar la captura se ve la pantalla'
          + ' completa.',
        pasos: [
          {
            titulo: 'Revisar cómo pagó',
            texto:
              'Tocar el turno en la grilla. En el detalle, Estado del pago dice si el cliente pagó la seña o el '
              + 'total, y al lado del monto figura el medio: Mercado Pago o el que se anotó en el mostrador.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/01-como-pago',
              alt: 'Estado del pago Seña pagada y la seña pagada con Mercado Pago en el detalle de la reserva, marcados con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-01-como-pago', width: 311, height: 220 },
            },
          },
          {
            titulo: 'Tocar Cancelar reserva',
            texto:
              'Está abajo del detalle. Si el turno tiene muchas acciones, está en el menú de los tres puntos, '
              + 'arriba a la derecha.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/02-cancelar-reserva',
              alt: 'Botón Cancelar reserva abajo del detalle de la reserva, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-02-cancelar-reserva', width: 260, height: 107 },
            },
          },
          {
            titulo: 'Anotar el motivo',
            texto:
              'El motivo es opcional. Queda en las notas de la reserva, para saber después por qué se canceló.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/03-motivo',
              alt: 'Campo Motivo de cancelación con el texto Se suspende por lluvia, marcado con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-03-motivo', width: 509, height: 157 },
            },
          },
          {
            titulo: 'Confirmar la cancelación',
            texto:
              'Tocar Confirmar cancelación. El horario queda libre en la grilla y al cliente le llega un aviso '
              + 'con lo que pasa con su plata. La cancelación no se deshace.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/04-confirmar-cancelacion',
              alt: 'Botón Confirmar cancelación del diálogo, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-04-confirmar-cancelacion', width: 350, height: 107 },
            },
          },
          {
            titulo: 'Lo de Mercado Pago vuelve solo',
            texto:
              'Si pagó con Mercado Pago, Vibe le devuelve ese pago al mismo medio. La reserva cancelada se abre'
              + ' desde la ficha del cliente, en Clientes: Estado del pago dice Reembolsado y abajo figura el '
              + 'monto devuelto.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/05-reembolsado',
              alt: 'Estado del pago Reembolsado y el monto reembolsado de una seña pagada con Mercado Pago, marcados con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-05-reembolsado', width: 331, height: 270 },
            },
          },
          {
            titulo: 'Lo cobrado a mano lo devuelve el complejo',
            texto:
              'Si el cobro fue en el mostrador, en efectivo o con otro medio, el detalle dice Falta devolver y '
              + 'muestra el Monto a devolver.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/06-monto-a-devolver',
              alt: 'Monto a devolver de una seña cobrada en efectivo, con la indicación de devolvérsela al cliente, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-06-monto-a-devolver', width: 518, height: 135 },
            },
          },
          {
            titulo: 'Marcar la devolución',
            texto:
              'Después de entregar la plata, tocar Marcar devolución realizada y confirmar el monto.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/07-marcar-devolucion',
              alt: 'Botón Marcar devolución realizada abajo del detalle de la reserva cancelada, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-07-marcar-devolucion', width: 331, height: 107 },
            },
          },
          {
            titulo: 'Definir hasta cuándo cancela el cliente',
            texto:
              'En Configuración, Horas de cancelación define con cuántas horas de anticipación el cliente puede '
              + 'cancelar y recuperar lo que pagó. Al terminar, tocar Guardar cambios.',
            imagen: {
              src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/08-horas-de-cancelacion',
              alt: 'Campo Horas de cancelación en la configuración del complejo, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/cancelar-una-reserva-y-devolver/zoom-08-horas-de-cancelacion', width: 358, height: 153 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Cuando cancela el cliente',
        parrafos: [
          'Al reservar, el cliente recibe un link para cancelar. Si cancela con más anticipación que las horas '
            + 'de cancelación del complejo, lo que pagó con Mercado Pago se le devuelve solo, y lo que pagó en el '
            + 'mostrador queda como monto a devolver, igual que cuando cancela el complejo.',
          'Si cancela más tarde, la página se lo avisa antes de confirmar: la reserva se cancela y lo que '
            + 'pagó no se devuelve. Desde el panel, en cambio, la devolución corre siempre, sin importar cuánto'
            + ' falte para el turno.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué pasa con la seña si cancelo yo la reserva?',
        answer:
          'Se devuelve siempre, sin importar cuánto falte para el turno. Lo pagado con Mercado Pago vuelve solo '
          + 'al medio con que pagó el cliente, y lo cobrado en el mostrador queda como monto a devolver.',
      },
      {
        question: '¿Cuánto tarda en llegarle la devolución de Mercado Pago?',
        answer:
          'Vibe la envía a Mercado Pago al cancelar, y se acredita en los próximos días hábiles. Si Mercado'
          + ' Pago tarda en tomarla, la reserva dice Reembolso en curso hasta que se completa.',
      },
      {
        question: '¿Qué pasa si el cliente cancela fuera de plazo?',
        answer:
          'La reserva se cancela y lo que pagó no se devuelve. La página de cancelación se lo avisa antes '
          + 'de que confirme.',
      },
      {
        question: '¿Dónde encuentro una reserva cancelada?',
        answer:
          'Deja de verse en la grilla y el horario queda libre. Se abre desde la ficha del cliente, en Clientes, '
          + 'dentro de Reservas recientes.',
      },
    ],
    relacionados: ['configuracion-del-complejo', 'cobrar-una-reserva-en-el-mostrador', 'turnos-fijos'],
    guia: {
      slug: 'como-llenar-los-horarios-vacios-de-un-complejo',
      texto: 'Cómo llenar los horarios vacíos de un complejo',
    },
  },
  {
    slug: 'turnos-fijos',
    title: 'Cómo crear un turno fijo semanal',
    seoTitle: 'Turnos fijos semanales para tu complejo | Vibe',
    metaDescription:
      'Cómo cargar un turno fijo semanal en Vibe, cancelar una sola fecha cuando el cliente no viene y terminar '
      + 'el turno fijo desde la fecha que se elija.',
    excerpt:
      'El turno de todas las semanas se carga una vez, y se cancela una fecha o todo el turno fijo desde la '
      + 'grilla.',
    datePublished: '2026-11-16',
    respuesta:
      'Un turno fijo se carga como una reserva nueva con Repetir todas las semanas activado. Se define hasta '
      + 'cuándo se repite, y cada semana ocupa la cancha en la grilla con el nombre del cliente, sin volver a '
      + 'cargarlo. El día del turno, esa fecha pasa a ser una reserva y se cobra como cualquier otra. Si el cliente'
      + ' no viene una semana, se cancela solo esa fecha, y si deja de venir, se cancela el turno fijo desde la '
      + 'fecha que se elija.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en la grilla de reservas',
        intro:
          'Entrar a Reservas desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Activar Repetir todas las semanas',
            texto:
              'Tocar Nueva reserva y elegir la fecha del primer turno, la cancha, la duración y el horario. '
              + 'Abajo, activar Repetir todas las semanas.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/01-repetir-todas-las-semanas',
              alt: 'Interruptor Repetir todas las semanas en el formulario de Nueva reserva, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-01-repetir-todas-las-semanas', width: 513, height: 83 },
            },
          },
          {
            titulo: 'Elegir hasta cuándo',
            texto:
              'En Hasta cuándo las opciones son Sin fecha de fin, Hasta una fecha o Por N semanas, de 2 a 52.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/02-hasta-cuando',
              alt: 'Opciones Sin fecha de fin, Hasta y Por N semanas de Hasta cuándo, marcadas con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-02-hasta-cuando', width: 335, height: 208 },
            },
          },
          {
            titulo: 'Revisar el resumen',
            texto:
              'Después de cargar los datos del cliente, el último paso muestra qué día se repite, el horario, '
              + 'la cancha y desde cuándo. Cada turno se cobra como una reserva normal.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/03-resumen',
              alt: 'Resumen del turno fijo con el día, el horario, la cancha, desde y hasta, marcado con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-03-resumen', width: 509, height: 229 },
            },
          },
          {
            titulo: 'Crear el turno fijo',
            texto:
              'Tocar Crear turno fijo. Si la cancha ya está ocupada algún día, Vibe muestra esos días y permite '
              + 'decidir, para cada uno, si no se reserva o si ese turno va en otra cancha abierta.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/04-crear-turno-fijo',
              alt: 'Botón Crear turno fijo en el último paso de Nueva reserva, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-04-crear-turno-fijo', width: 320, height: 111 },
            },
          },
          {
            titulo: 'Encontrarlo en la grilla',
            texto:
              'Cada semana el turno fijo ocupa su cancha en la grilla, con el ícono de repetir y el nombre del '
              + 'cliente. Ese horario ya no se ofrece en la página de reservas.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/05-en-la-grilla',
              alt: 'Turno fijo de un cliente en la columna de Pádel 3 con el ícono de repetir, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-05-en-la-grilla', width: 264, height: 147 },
            },
          },
          {
            titulo: 'Abrir una fecha',
            texto:
              'Tocar el turno: el detalle dice qué día y a qué hora se repite, para qué cliente y en qué cancha. '
              + 'El día del turno, esa fecha pasa a ser una reserva como cualquier otra.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/06-repite',
              alt: 'Repite Todos los lunes a las 20:00 en el detalle de un turno fijo, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-06-repite', width: 321, height: 121 },
            },
          },
          {
            titulo: 'Cancelar solo esa fecha',
            texto:
              'Si el cliente avisa que una semana no viene, tocar Cancelar solo esta fecha.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/07-cancelar-solo-esta-fecha',
              alt: 'Botón Cancelar solo esta fecha abajo del detalle del turno fijo, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-07-cancelar-solo-esta-fecha', width: 322, height: 107 },
            },
          },
          {
            titulo: 'Confirmar',
            texto:
              'Tocar Cancelar esta fecha. Ese día la cancha queda libre y el turno fijo sigue en las demás '
              + 'semanas.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/08-liberar-esta-fecha',
              alt: 'Botón Cancelar esta fecha del diálogo Liberar esta fecha, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-08-liberar-esta-fecha', width: 502, height: 185 },
            },
          },
          {
            titulo: 'Terminar el turno fijo',
            texto:
              'Para darlo de baja, abrir la primera fecha que ya no va y tocar Cancelar turno fijo. Esa fecha y '
              + 'las siguientes quedan libres. Si alguna ya tiene su reserva sin pago, se cancela; si tiene un '
              + 'pago, se mantiene.',
            imagen: {
              src: '/tutoriales/pasos/turnos-fijos/09-cancelar-turno-fijo',
              alt: 'Botón Cancelar turno fijo del diálogo Cancelar el turno fijo, marcado con el número 9.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/turnos-fijos/zoom-09-cancelar-turno-fijo', width: 491, height: 195 },
            },
          },
        ],
      },
    ],
    faq: [
      {
        question: '¿Cómo se cobra un turno fijo?',
        answer:
          'Cada fecha se cobra como una reserva normal. El día del turno, esa fecha pasa a ser una reserva y se '
          + 'cobra desde su detalle, como cualquier otra.',
      },
      {
        question: '¿Qué pasa si la cancha ya está ocupada alguna semana?',
        answer:
          'Al crearlo, Vibe muestra los días ocupados y permite decidir para cada uno si no se reserva o si ese '
          + 'turno va en otra cancha abierta. Si el turno fijo no tiene fecha de fin, revisa las fechas del próximo'
          + ' año.',
      },
      {
        question: '¿Puedo cancelar la fecha de hoy?',
        answer:
          'Sí. Cuando esa fecha ya es una reserva, Cancelar solo esta fecha cancela esa reserva como '
          + 'cualquier otra, con la devolución que corresponda. El turno fijo sigue en las demás semanas.',
      },
      {
        question: '¿Al cliente le llega una confirmación cada semana?',
        answer:
          'No. Las fechas de un turno fijo no le mandan una confirmación de reserva por semana.',
      },
    ],
    relacionados: ['grilla-de-reservas', 'cancelar-una-reserva-y-devolver', 'base-de-clientes', 'canchas-abiertas'],
    guia: {
      slug: 'como-llenar-los-horarios-vacios-de-un-complejo',
      texto: 'Cómo llenar los horarios vacíos de un complejo',
    },
  },
  {
    slug: 'canchas-abiertas',
    title: 'Cómo publicar una cancha abierta para que los jugadores se anoten',
    seoTitle: 'Canchas abiertas con inscripción y pago online | Vibe',
    metaDescription:
      'Cómo publicar canchas abiertas en Vibe: con canchas, cupo y precio por persona. Los jugadores se anotan '
      + 'y pagan desde la página.',
    excerpt:
      'Un horario publicado con cupo y precio: los jugadores se anotan y pagan desde la página, y el panel '
      + 'muestra quién viene.',
    datePublished: '2026-11-16',
    respuesta:
      'Canchas abiertas es un evento con horario, canchas, cupo y precio por persona. Se crea en Eventos, y las '
      + 'canchas elegidas quedan bloqueadas para otras reservas durante ese horario. El evento aparece en la página'
      + ' del complejo: cada jugador se anota con sus datos y paga su lugar con Mercado Pago. El detalle del evento'
      + ' muestra quién se anotó y quién pagó. Si el evento se cancela, las canchas quedan libres y a cada persona '
      + 'que pagó se le devuelve todo por Mercado Pago.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, de Eventos a la página',
        intro:
          'Entrar a Eventos desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Tocar Crear evento',
            texto:
              'En la pestaña Canchas abiertas, tocar Crear evento.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/01-crear-evento',
              alt: 'Botón Crear evento en la pestaña Canchas abiertas de Eventos, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-01-crear-evento', width: 342, height: 125 },
            },
          },
          {
            titulo: 'Poner nombre, fecha y horario',
            texto:
              'Escribir el nombre del evento, por ejemplo Americano de los sábados, y elegir el deporte, la fecha'
              + ' y el horario, desde y hasta. Un evento dura entre 30 minutos y 12 horas.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/02-nombre-fecha-horario',
              alt: 'Campos Nombre del evento, Deporte, Fecha, Desde y Hasta del formulario Crear evento, marcados con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-02-nombre-fecha-horario', width: 517, height: 361 },
            },
          },
          {
            titulo: 'Elegir las canchas',
            texto:
              'Viene marcado Todas las canchas. Para usar solo algunas, desmarcarlo y elegir cuáles. Durante el '
              + 'evento, esas canchas no reciben reservas.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/03-canchas',
              alt: 'Lista de canchas con Pádel 3 y Pádel 4 elegidas en Crear evento, marcada con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-03-canchas', width: 517, height: 207 },
            },
          },
          {
            titulo: 'Definir el cupo y el precio',
            texto:
              'Cupo es cuántas personas se pueden anotar. Precio por persona, lo que paga cada una por su lugar. '
              + 'El costo del servicio de pago se suma aparte.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/04-cupo-y-precio',
              alt: 'Campos Cupo y Precio por persona de Crear evento, marcados con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-04-cupo-y-precio', width: 517, height: 155 },
            },
          },
          {
            titulo: 'Crear el evento',
            texto:
              'Tocar Crear evento. Si alguna cancha ya tiene una reserva, un bloqueo, un turno fijo u otro evento'
              + ' en ese horario, Vibe indica en cuál, para cambiar el horario o sacarla del evento.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/05-crear',
              alt: 'Botón Crear evento al pie del formulario, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-05-crear', width: 364, height: 147 },
            },
          },
          {
            titulo: 'Mirar las canchas tomadas en la grilla',
            texto:
              'En Reservas, ese día cada cancha del evento muestra Canchas abiertas con el nombre del evento y el'
              + ' horario. Nadie puede reservarlas en ese horario.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/06-en-la-grilla',
              alt: 'Bloques Canchas abiertas de un evento en las columnas de Pádel 3 y Pádel 4 de la grilla, marcados con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-06-en-la-grilla', width: 464, height: 177 },
            },
          },
          {
            titulo: 'Los jugadores se anotan desde la página',
            texto:
              'El evento aparece en la página del complejo, en Canchas abiertas, con la fecha, el horario y las '
              + 'canchas. Cada jugador toca Inscribirme, carga su nombre, apellido y teléfono, y paga su lugar con '
              + 'Mercado Pago.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/07-pagina-publica',
              alt: 'Página pública de un evento con la fecha, el horario, el nombre y las canchas, marcada con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-07-pagina-publica', width: 419, height: 327 },
            },
          },
          {
            titulo: 'Mirar quién se anotó',
            texto:
              'Tocar el evento en Eventos. El detalle muestra el horario, las canchas, el cupo y la lista de '
              + 'participantes, con el teléfono de cada uno y si ya pagó.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/08-participantes',
              alt: 'Participantes de un evento con el primer jugador y la marca Pagó, marcados con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-08-participantes', width: 518, height: 159 },
            },
          },
          {
            titulo: 'Cancelar el evento si hace falta',
            texto:
              'Abajo del detalle, tocar Cancelar evento y confirmar con Sí, cancelar evento. Las canchas quedan '
              + 'libres y a cada persona que pagó se le devuelve todo por Mercado Pago, servicio incluido. Si dejó '
              + 'un email, le llega el aviso.',
            imagen: {
              src: '/tutoriales/pasos/canchas-abiertas/09-cancelar-evento',
              alt: 'Botón Sí, cancelar evento del diálogo Cancelar el evento, marcado con el número 9.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/canchas-abiertas/zoom-09-cancelar-evento', width: 496, height: 205 },
            },
          },
        ],
      },
    ],
    faq: [
      {
        question: '¿Se pueden reservar esas canchas durante el evento?',
        answer:
          'No. Mientras dura el evento, las canchas elegidas quedan bloqueadas para otras reservas. Si el evento '
          + 'se cancela, vuelven a quedar libres.',
      },
      {
        question: '¿Un jugador puede cancelar su lugar?',
        answer:
          'Sí, desde la página de su inscripción, con Cancelar mi lugar. Si cancela dentro del plazo de '
          + 'cancelación del complejo, lo que pagó se le devuelve solo. Fuera de ese plazo, no se devuelve.',
      },
      {
        question: '¿Qué pasa cuando se llena el cupo?',
        answer:
          'El evento figura como Completo en la página y nadie más se puede anotar.',
      },
    ],
    guia: {
      slug: 'software-para-canchas-de-padel',
      texto: 'Software para canchas de pádel',
    },
    relacionados: ['torneos', 'turnos-fijos', 'grilla-de-reservas'],
  },
  {
    slug: 'torneos',
    title: 'Cómo armar un torneo con inscripción, zonas y cuadro',
    seoTitle: 'Torneos con inscripción online, zonas y cuadro | Vibe',
    metaDescription:
      'Cómo armar un torneo en Vibe: categorías con cupo y precio por pareja, inscripción y pago online, '
      + 'zonas, cuadro y resultados.',
    excerpt: 'Las parejas se inscriben y pagan desde la página, y Vibe arma zonas y cuadro con los resultados cargados.',
    datePublished: '2026-11-16',
    respuesta:
      'Un torneo se crea en Eventos, en la pestaña Torneos, con sus días y una o más categorías. Cada categoría '
      + 'tiene su cupo de parejas, su precio por pareja y su formato: zonas y cuadro o eliminación directa. Las '
      + 'parejas se inscriben desde la página del complejo y paga una sola persona por la pareja con Mercado Pago. '
      + 'Al cerrar la inscripción se sortea y Vibe arma las zonas y el cuadro con las parejas que pagaron. Cada '
      + 'partido se programa en una cancha, que queda ocupada en la grilla, y con los resultados cargados los '
      + 'jugadores siguen las posiciones y el cuadro desde la misma página.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, de la inscripción a la final',
        intro:
          'Entrar a Eventos desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Tocar Crear torneo',
            texto:
              'Abrir la pestaña Torneos y tocar Crear torneo.',
            imagen: {
              src: '/tutoriales/pasos/torneos/01-crear-torneo',
              alt: 'Botón Crear torneo en la pestaña Torneos de Eventos, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-01-crear-torneo', width: 339, height: 125 },
            },
          },
          {
            titulo: 'Cargar los datos del torneo',
            texto:
              'Poner el nombre, el deporte, el primer día y el último día. Un torneo puede durar hasta 60 días.',
            imagen: {
              src: '/tutoriales/pasos/torneos/02-datos-del-torneo',
              alt: 'Campos Nombre del torneo, Deporte, Primer día y Último día de Crear torneo, marcados con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-02-datos-del-torneo', width: 517, height: 361 },
            },
          },
          {
            titulo: 'Agregar una categoría',
            texto:
              'Tocar Siguiente y después Agregar categoría. Cada categoría lleva su nombre, el formato, el cupo '
              + 'de parejas y el precio por pareja. Paga una sola persona por la pareja, y el costo del servicio de'
              + ' pago se suma aparte.',
            imagen: {
              src: '/tutoriales/pasos/torneos/03-categoria',
              alt: 'Campos Nombre, Formato, Cupo y Precio por pareja de una categoría, marcados con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-03-categoria', width: 517, height: 245 },
            },
          },
          {
            titulo: 'Definir cómo se juega',
            texto:
              'Tocar Siguiente. Con zonas y cuadro se elige cuántas parejas van por zona y cuántas pasan al '
              + 'cuadro. También el formato de partido, los games por set, la duración de cada partido y si el '
              + 'tercer set es un súper tie-break. Tocar Guardar categoría y sumar las que hagan falta.',
            imagen: {
              src: '/tutoriales/pasos/torneos/04-como-se-juega',
              alt: 'Opciones de Cómo se juega: parejas por zona, pasan por zona, formato de partido, games, duración y súper tie-break, marcadas con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-04-como-se-juega', width: 517, height: 415 },
            },
          },
          {
            titulo: 'Revisar y crear el torneo',
            texto:
              'Tocar Siguiente para ver el resumen del torneo y de cada categoría. Si está todo bien, tocar Crear'
              + ' torneo.',
            imagen: {
              src: '/tutoriales/pasos/torneos/05-revisar-y-crear',
              alt: 'Botón Crear torneo debajo del resumen de las categorías, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-05-revisar-y-crear', width: 485, height: 235 },
            },
          },
          {
            titulo: 'Mirar las parejas inscriptas',
            texto:
              'Abrir el torneo desde la lista. En Parejas aparece cada pareja con sus teléfonos y lo que pagó, y '
              + 'el cupo dice cuántas se anotaron.',
            imagen: {
              src: '/tutoriales/pasos/torneos/06-parejas',
              alt: 'Primera pareja inscripta con sus teléfonos y lo que pagó, marcada con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-06-parejas', width: 306, height: 119 },
            },
          },
          {
            titulo: 'Sortear las zonas y el cuadro',
            texto:
              'Para cerrar la inscripción, tocar Sortear. Vibe arma las zonas y el cuadro con las parejas que ya '
              + 'pagaron. Ordenar cabezas de serie permite elegir el orden de las mejores; las que queden sin '
              + 'ordenar van al azar. Se puede sortear de nuevo mientras no haya resultados cargados.',
            imagen: {
              src: '/tutoriales/pasos/torneos/07-sortear',
              alt: 'Botones Ordenar cabezas de serie y Sortear de la tarjeta Sorteo, marcados con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-07-sortear', width: 514, height: 111 },
            },
          },
          {
            titulo: 'Seguir las posiciones de cada zona',
            texto:
              'En Zonas, cada zona tiene su tabla con partidos jugados, ganados y perdidos, sets y games. Las '
              + 'parejas que pasan al cuadro dicen Clasifica.',
            imagen: {
              src: '/tutoriales/pasos/torneos/08-zonas',
              alt: 'Tabla de posiciones de la Zona A con dos parejas que clasifican, marcada con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-08-zonas', width: 506, height: 332 },
            },
          },
          {
            titulo: 'Mirar el cuadro',
            texto:
              'En Cuadro está cada ronda hasta la final. Las parejas que clasifican de las zonas y las que ganan '
              + 'cada partido avanzan solas.',
            imagen: {
              src: '/tutoriales/pasos/torneos/09-cuadro',
              alt: 'Cuadro con las semifinales y la final de una categoría, marcado con el número 9.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-09-cuadro', width: 514, height: 305 },
            },
          },
          {
            titulo: 'Programar cada partido',
            texto:
              'En Partidos, tocar Programar y elegir el día, la hora, la cancha y la duración. Si esa cancha ya '
              + 'está ocupada en ese horario, Vibe avisa.',
            imagen: {
              src: '/tutoriales/pasos/torneos/10-programar',
              alt: 'Campos Día, Hora, Cancha y Duración del diálogo Programar partido, marcados con el número 10.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-10-programar', width: 517, height: 297 },
            },
          },
          {
            titulo: 'Cargar el resultado',
            texto:
              'Tocar Cargar resultado. Se puede marcar solo quién ganó, cargar el resultado por sets o marcar '
              + 'W.O. si una pareja no se presentó. El ganador pasa de ronda.',
            imagen: {
              src: '/tutoriales/pasos/torneos/11-cargar-resultado',
              alt: 'Opciones Quién ganó, Cargar resultado por sets y W.O. del diálogo Resultado del partido, marcadas con el número 11.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-11-cargar-resultado', width: 461, height: 271 },
            },
          },
          {
            titulo: 'Encontrar los partidos en la grilla',
            texto:
              'Cada partido programado ocupa su cancha en la grilla de Reservas, con la categoría y las dos '
              + 'parejas. Nadie más puede reservar esa cancha en ese horario.',
            imagen: {
              src: '/tutoriales/pasos/torneos/12-en-la-grilla',
              alt: 'Partido de torneo en la columna de Pádel 3 de la grilla, marcado con el número 12.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-12-en-la-grilla', width: 264, height: 149 },
            },
          },
          {
            titulo: 'Los jugadores lo siguen desde la página',
            texto:
              'En la página del complejo, el torneo muestra cada categoría con su formato. Las parejas se '
              + 'inscriben con Inscribir mi pareja y, después del sorteo, todos ven las zonas, los partidos, el '
              + 'cuadro y los resultados.',
            imagen: {
              src: '/tutoriales/pasos/torneos/13-pagina-publica',
              alt: 'Tabla de posiciones de la Zona A en la página pública del torneo, marcada con el número 13.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/torneos/zoom-13-pagina-publica', width: 446, height: 344 },
            },
          },
        ],
      },
    ],
    faq: [
      {
        question: '¿Cómo se cobra la cancha de cada partido?',
        answer:
          'Al crear la categoría se puede poner un monto de cancha por partido, por pareja. Ese monto no se paga '
          + 'online: se cobra en el complejo el día del partido. También se puede agregar después con Agregar monto'
          + ' de cancha.',
      },
      {
        question: '¿Qué pasa si cancelo el torneo o una categoría?',
        answer:
          'Se cancelan sus partidos y las canchas quedan libres. A cada pareja que pagó se le devuelve todo'
          + ' por Mercado Pago, servicio incluido, y le llega un aviso por email si dejó uno.',
      },
      {
        question: '¿Puedo corregir un resultado?',
        answer:
          'Sí, con Corregir resultado, mientras el partido siguiente de esas parejas no tenga resultado '
          + 'cargado.',
      },
    ],
    guia: {
      slug: 'software-para-canchas-de-padel',
      texto: 'Qué pide un club de pádel a su software',
    },
    relacionados: ['canchas-abiertas', 'grilla-de-reservas', 'turnos-fijos'],
  },
  {
    slug: 'agregar-y-editar-canchas',
    title: 'Cómo agregar, editar y desactivar canchas',
    seoTitle: 'Cómo agregar y editar canchas en tu complejo | Vibe',
    metaDescription:
      'Cómo agregar una cancha en Vibe con su deporte, tipo y superficie, editarla, '
      + 'desactivarla por un tiempo o eliminarla, y dónde cargar sus precios.',
    excerpt: 'Cada cancha se carga con su deporte y su tipo, y después se puede editar, desactivar o eliminar.',
    datePublished: '2026-11-16',
    respuesta:
      'En Canchas, Agregar cancha pide el nombre, el deporte, el tipo de cancha y, de forma opcional, la '
      + 'superficie y si tiene iluminación, que los jugadores ven al elegirla. Al crearla se abren sus precios, que'
      + ' se cargan por día y por horario. Después se edita desde los tres puntos de su fila. Una cancha fuera de '
      + 'uso por un tiempo se puede desactivar: deja de aparecer en la página y en la grilla, y sus reservas siguen'
      + ' vigentes. Si no se va a usar más, se elimina.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Canchas',
        intro:
          'Entrar a Canchas desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Tocar Agregar cancha',
            texto:
              'Arriba a la derecha de Canchas, tocar Agregar cancha.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/01-agregar-cancha',
              alt: 'Botón Agregar cancha arriba a la derecha de Canchas, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-01-agregar-cancha', width: 323, height: 145 },
            },
          },
          {
            titulo: 'Poner el nombre, el deporte y el tipo',
            texto:
              'Escribir el nombre que la va a identificar en la grilla, elegir el deporte y si es techada, '
              + 'descubierta o semi cubierta.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/02-nombre-deporte-y-tipo',
              alt: 'Campos Nombre, Deporte y Tipo de cancha del formulario Agregar cancha, marcados con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-02-nombre-deporte-y-tipo', width: 515, height: 317 },
            },
          },
          {
            titulo: 'Sumar los detalles',
            texto:
              'Elegir la superficie y marcar Tiene iluminación si la cancha tiene luz. Los dos son opcionales, y '
              + 'los jugadores los ven debajo del nombre de la cancha junto con el tipo.',
            // No capture until it is recaptured: the old one showed a description field the form no longer has.
          },
          {
            titulo: 'Tocar Crear',
            texto:
              'Tocar Crear. La cancha aparece activa en la lista.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/04-crear',
              alt: 'Botón Crear al pie del formulario Agregar cancha, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-04-crear', width: 265, height: 123 },
            },
          },
          {
            titulo: 'Cargar sus precios',
            texto:
              'Al crearla se abren sus precios. Se carga un precio por día y, si hace falta, franjas con otro '
              + 'precio. Hasta que tenga precios, no se ofrece en la página de reservas.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/05-precios-de-la-cancha',
              alt: 'Ventana Precios de la cancha nueva con la aclaración Los precios son por hora, marcada con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-05-precios-de-la-cancha', width: 388, height: 222 },
            },
          },
          {
            titulo: 'Editarla en cualquier momento',
            texto:
              'Tocar los tres puntos de su fila y elegir Editar. Se abre el mismo formulario: hacer los cambios y'
              + ' tocar Guardar. En ese menú, Precios abre sus precios.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/06-editar',
              alt: 'Opción Editar del menú de tres puntos de una cancha, marcada con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-06-editar', width: 260, height: 171 },
            },
          },
          {
            titulo: 'Desactivarla con el interruptor',
            texto:
              'En la columna Estado, el interruptor dice si la cancha está activa. Para cerrarla por un tiempo, '
              + 'por ejemplo por un arreglo, hay que tocarlo.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/07-estado',
              alt: 'Interruptor de la columna Estado de una cancha, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-07-estado', width: 353, height: 115 },
            },
          },
          {
            titulo: 'Confirmar',
            texto:
              'Tocar Desactivar. Deja de aparecer en la página de reservas y en la grilla, y no se le cargan '
              + 'reservas nuevas. Las que ya tiene siguen vigentes. Para volver a usarla, tocar el interruptor otra'
              + ' vez.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/08-desactivar',
              alt: 'Botón Desactivar del aviso que pregunta si desactivar la cancha, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-08-desactivar', width: 481, height: 243 },
            },
          },
          {
            titulo: 'Eliminarla si ya no se usa',
            texto:
              'En los tres puntos, tocar Eliminar y confirmar. No se puede deshacer. Si la cancha tiene reservas,'
              + ' canchas abiertas o turnos fijos por delante, Vibe no permite eliminarla hasta que se cancelen.',
            imagen: {
              src: '/tutoriales/pasos/agregar-y-editar-canchas/09-eliminar',
              alt: 'Botón Eliminar del aviso Eliminar cancha, marcado con el número 9.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/agregar-y-editar-canchas/zoom-09-eliminar', width: 462, height: 243 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Los precios de cada cancha',
        parrafos: [
          'Cómo cargar el precio de cada día y una franja más cara para la noche está en el tutorial de <a '
            + 'href="/tutoriales/precios-por-horario">precios por horario</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué diferencia hay entre desactivar y eliminar una cancha?',
        answer:
          'Desactivarla la saca de la página y de la grilla por un tiempo, y se vuelve a activar con el mismo '
          + 'interruptor. Sus reservas siguen vigentes. Eliminarla la saca para siempre, y solo se puede si no '
          + 'tiene reservas, canchas abiertas ni turnos fijos por delante.',
      },
      {
        question: '¿Puedo cerrar un horario de una cancha sin desactivarla?',
        answer:
          'Sí. Desde la grilla de Reservas, Bloquear horario cierra un día y un horario puntual, y el resto de la'
          + ' cancha sigue disponible.',
      },
      {
        question: '¿Dónde ven los jugadores la superficie y la iluminación?',
        answer:
          'En la página de reservas, debajo del nombre de cada cancha y junto con si es techada, descubierta o '
          + 'semi cubierta, al elegir la cancha.',
      },
    ],
    guia: {
      slug: 'software-para-canchas-de-futbol-5',
      texto: 'Qué pide un complejo de fútbol 5 a su software',
    },
    relacionados: ['precios-por-horario', 'grilla-de-reservas', 'configuracion-del-complejo'],
  },
  {
    slug: 'bloquear-un-cliente',
    title: 'Cómo bloquear a un cliente para que no reserve online',
    seoTitle: 'Cómo bloquear a un cliente para que no reserve online | Vibe',
    metaDescription:
      'Cómo bloquear a un cliente desde Clientes en Vibe para que no reserve online, qué'
      + ' ve cuando intenta reservar y cómo desbloquearlo.',
    excerpt:
      'Desde la base de clientes se puede bloquear a alguien para que no reserve online, y desbloquearlo en '
      + 'cualquier momento.',
    datePublished: '2026-11-16',
    respuesta:
      'Bloquear a un cliente cuida los horarios: mientras esté bloqueado, no puede reservar online ni anotarse en'
      + ' canchas abiertas o torneos desde la página del complejo. Se hace desde Clientes, en los tres puntos de su'
      + ' fila, con Bloquear. Si intenta pagar una reserva, la página le pide que se comunique con el complejo. Las'
      + ' reservas que ya tenía siguen igual. Para levantar el bloqueo, está Desbloquear en el mismo menú.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Clientes',
        intro:
          'Entrar a Clientes desde el menú de la izquierda. El número marcado en cada captura es el del paso. Al '
          + 'tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Buscar al cliente',
            texto:
              'Escribir su nombre en el buscador de Clientes.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/01-buscar',
              alt: 'Buscador de Clientes con un nombre escrito y el cliente encontrado abajo, marcado con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-01-buscar', width: 417, height: 183 },
            },
          },
          {
            titulo: 'Abrir su menú',
            texto:
              'En su fila, tocar los tres puntos de la columna Acciones.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/02-menu-del-cliente',
              alt: 'Botón de tres puntos en la columna Acciones de un cliente, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-02-menu-del-cliente', width: 299, height: 139 },
            },
          },
          {
            titulo: 'Tocar Bloquear',
            texto:
              'Tocar Bloquear. El mismo menú tiene WhatsApp y Llamar, para hablar antes con el cliente.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/03-bloquear',
              alt: 'Opción Bloquear del menú del cliente, debajo de WhatsApp y Llamar, marcada con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-03-bloquear', width: 295, height: 179 },
            },
          },
          {
            titulo: 'Confirmar',
            texto:
              'Tocar Bloquear en el aviso. Desde ese momento no puede hacer reservas online en el complejo.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/04-confirmar-bloqueo',
              alt: 'Botón Bloquear del aviso que dice No podrá hacer reservas online en el complejo, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-04-confirmar-bloqueo', width: 468, height: 223 },
            },
          },
          {
            titulo: 'El bloqueo en su ficha',
            texto:
              'Su ficha dice Bloqueado debajo del nombre, y en la lista su fila se ve más tenue.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/05-bloqueado',
              alt: 'Nombre del cliente con la etiqueta Bloqueado en su ficha, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-05-bloqueado', width: 349, height: 172 },
            },
          },
          {
            titulo: 'Qué ve el cliente',
            texto:
              'Si intenta reservar desde la página, elige el turno y carga sus datos. Al tocar Pagar de manera '
              + 'segura le aparece La cuenta está bloqueada. Contactar al complejo. No se le cobra nada.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/06-lo-que-ve',
              alt: 'Aviso La cuenta está bloqueada. Contactar al complejo, en la página de reservas, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-06-lo-que-ve', width: 457, height: 160 },
            },
          },
          {
            titulo: 'Desbloquearlo en cualquier momento',
            texto:
              'En los mismos tres puntos, la opción ahora dice Desbloquear.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/07-desbloquear',
              alt: 'Opción Desbloquear del menú del cliente, marcada con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-07-desbloquear', width: 298, height: 179 },
            },
          },
          {
            titulo: 'Confirmar',
            texto:
              'Tocar Desbloquear. Desde ese momento puede volver a reservar online.',
            imagen: {
              src: '/tutoriales/pasos/bloquear-un-cliente/08-confirmar-desbloqueo',
              alt: 'Botón Desbloquear del aviso que dice Podrá volver a hacer reservas online, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/bloquear-un-cliente/zoom-08-confirmar-desbloqueo', width: 494, height: 223 },
            },
          },
        ],
      },
    ],
    faq: [
      {
        question: '¿Qué pasa con las reservas que ya tenía?',
        answer:
          'Siguen como estaban. Bloquear no cancela nada, solo frena las reservas nuevas. Para liberar un turno, '
          + 'hay que cancelarlo desde la grilla.',
      },
      {
        question: '¿Puedo cargarle una reserva yo desde el panel?',
        answer:
          'No mientras esté bloqueado. Para darle un turno, primero hay que desbloquearlo.',
      },
      {
        question: '¿Al cliente le llega un aviso cuando lo bloqueo?',
        answer:
          'No. Lo ve recién si intenta reservar online o anotarse en canchas abiertas o un torneo: la página '
          + 'le pide que se comunique con el complejo.',
      },
    ],
    relacionados: ['base-de-clientes', 'asistencia-de-cada-turno', 'grilla-de-reservas'],
  },
  {
    slug: 'perfil-del-complejo-y-link-publico',
    title: 'Cómo armar el perfil del complejo y compartir tu link',
    seoTitle: 'Cómo armar el perfil de tu complejo y tu link | Vibe',
    metaDescription:
      'Cómo cargar la portada, el logo, los datos y los servicios del complejo en Vibe, copiar el '
      + 'link de la página de reservas y qué ven los jugadores.',
    excerpt: 'La portada, el logo, los datos y los servicios del complejo, y el link para compartir con los jugadores.',
    datePublished: '2026-11-16',
    respuesta:
      'El perfil del complejo es lo que ven los jugadores cuando abren su link. Se arma en Configuración, pestaña'
      + ' General: portada, logo, nombre, URL pública, descripción, dirección, teléfono, email, Instagram y '
      + 'servicios, y se guarda con Guardar cambios. Los horarios se cargan en la pestaña Horarios. El link está '
      + 'arriba de todo en el Dashboard, con el botón Copiar enlace, y los jugadores lo pasan desde Compartir, en '
      + 'la misma página.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, de Configuración a la página',
        intro:
          'El recorrido empieza en Configuración, pasa por el Dashboard y termina en la página de reservas. El '
          + 'número marcado en cada captura es el del paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Tocar la portada',
            texto:
              'En Configuración, la pestaña General abre con la portada y el logo, puestos como se ven en la '
              + 'página. Tocar la portada permite elegir una imagen. Puede ser JPG, PNG o WebP, de hasta 5 MB.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/01-portada',
              alt: 'Portada del complejo arriba de la pestaña General, marcada con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-01-portada', width: 509, height: 345 },
            },
          },
          {
            titulo: 'Tocar el logo',
            texto:
              'El logo va sobre la esquina de la portada. Para cambiarlo, tocarlo. Para quitar una imagen, pasar '
              + 'por encima y tocar el tacho que aparece arriba a la derecha.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/02-logo',
              alt: 'Logo del complejo sobre la esquina de la portada, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-02-logo', width: 309, height: 209 },
            },
          },
          {
            titulo: 'Recortarla y guardar',
            texto:
              'Antes de subirla, se puede mover la imagen y usar Zoom para elegir qué se ve. Después, tocar Guardar.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/03-recortar',
              alt: 'Botón Guardar de la ventana Recortar la imagen, debajo del control de Zoom, marcado con el número 3.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-03-recortar', width: 516, height: 567 },
            },
          },
          {
            titulo: 'Revisar el nombre y la URL pública',
            texto:
              'El nombre es el que ven los jugadores. La URL pública es la última parte del link de la página. Al'
              + ' cambiarla, los links y códigos QR ya compartidos dejan de funcionar.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/04-nombre-y-url',
              alt: 'Campos Nombre del complejo y URL pública, marcados con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-04-nombre-y-url', width: 511, height: 211 },
            },
          },
          {
            titulo: 'Escribir la descripción',
            texto:
              'Contar cómo es el complejo: las canchas, los servicios y qué lo hace distinto. Tiene hasta 600 '
              + 'caracteres.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/05-descripcion',
              alt: 'Campo Descripción con el contador de caracteres, marcado con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-05-descripcion', width: 491, height: 183 },
            },
          },
          {
            titulo: 'Cargar la dirección y el contacto',
            texto:
              'Escribir la dirección y elegirla entre las sugerencias. La dirección y el Instagram aparecen '
              + 'en la página. El teléfono y el email quedan como datos de contacto del complejo.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/06-direccion-y-contacto',
              alt: 'Campos Dirección, Teléfono, Email de contacto e Instagram, marcados con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-06-direccion-y-contacto', width: 495, height: 351 },
            },
          },
          {
            titulo: 'Marcar los servicios',
            texto:
              'Tildar lo que tiene el complejo, como estacionamiento, vestuarios, bar o parrilla. Se muestran en '
              + 'la página para que un jugador sepa qué encuentra en el club.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/07-servicios',
              alt: 'Lista de servicios con casillas, algunos tildados, marcada con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-07-servicios', width: 511, height: 571 },
            },
          },
          {
            titulo: 'Guardar los cambios',
            texto:
              'Al final de General, tocar Guardar cambios. La portada y el logo se guardan solos al recortarlos.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/08-guardar',
              alt: 'Botón Guardar cambios al final de la pestaña General, marcado con el número 8.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-08-guardar', width: 305, height: 113 },
            },
          },
          {
            titulo: 'Copiar el link',
            texto:
              'En el Dashboard, arriba de todo, está el link de la página. Tocar Copiar enlace y pegarlo en '
              + 'WhatsApp, en Instagram o donde haga falta.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/09-copiar-enlace',
              alt: 'Link de la página de reservas con el botón Copiar enlace en el Dashboard, marcados con el número 9.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-09-copiar-enlace', width: 435, height: 91 },
            },
          },
          {
            titulo: 'Así lo ven los jugadores',
            texto:
              'Al abrir el link ven la portada, el logo, el nombre, la dirección y cómo contactar al complejo. '
              + 'Debajo están las canchas, los horarios de cada día y los turnos para reservar.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/10-pagina-publica',
              alt: 'Nombre, dirección, teléfono, email e Instagram del complejo en su página pública, marcados con el número 10.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-10-pagina-publica', width: 457, height: 343 },
            },
          },
          {
            titulo: 'Lo pueden compartir',
            texto:
              'Con Compartir, en el celular se abren las opciones para compartir del teléfono, y en la '
              + 'computadora se copia el link.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/11-compartir',
              alt: 'Botón Compartir debajo de la portada en la página pública, marcado con el número 11.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-11-compartir', width: 415, height: 137 },
            },
          },
          {
            titulo: 'Y ven los servicios',
            texto:
              'Al final de la página aparecen los servicios marcados en el paso 7.',
            imagen: {
              src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/12-servicios',
              alt: 'Servicios del complejo al pie de su página pública, marcados con el número 12.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/perfil-del-complejo-y-link-publico/zoom-12-servicios', width: 507, height: 185 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Los horarios de la página',
        parrafos: [
          'Los días y horarios que ven los jugadores salen de la pestaña Horarios de Configuración. Cómo '
            + 'cargarlos está en el tutorial de <a href="/tutoriales/configuracion-del-complejo">configuración '
            + 'del complejo</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Puedo cambiar la URL de mi página?',
        answer:
          'Sí, desde URL pública en la pestaña General. Al cambiarla, los links y códigos QR ya compartidos dejan'
          + ' de funcionar, así que conviene elegirla una vez y dejarla.',
      },
      {
        question: '¿Qué medida tienen que tener las imágenes?',
        answer:
          'El logo se ve mejor cuadrado, de 512 por 512 píxeles, y la portada de 1280 por 720. Pueden ser JPG, '
          + 'PNG o WebP de hasta 5 MB, y antes de subirlas se elige qué parte se ve.',
      },
      {
        question: '¿Los jugadores necesitan una cuenta para usar el link?',
        answer:
          'No. Entran al link, eligen cancha y horario y reservan. No necesitan app ni cuenta.',
      },
    ],
    relacionados: ['panel-de-control', 'configuracion-del-complejo', 'conectar-mercado-pago'],
  },
  {
    slug: 'conectar-mercado-pago',
    title: 'Cómo conectar Mercado Pago y definir la política de cancelación',
    seoTitle: 'Cómo conectar Mercado Pago a tu complejo en Vibe | Vibe',
    metaDescription:
      'Cómo conectar Mercado Pago en Vibe para cobrar la seña al reservar, y elegir '
      + 'el porcentaje de seña y las horas para cancelar sin cargo.',
    excerpt: 'La cuenta se conecta una vez y la seña de cada reserva online entra directo a Mercado Pago.',
    datePublished: '2026-11-16',
    respuesta:
      'En Configuración, pestaña Cobros, hay que tocar Conectar Mercado Pago y autorizar la conexión en la página'
      + ' de Mercado Pago. Al volver, Cobros dice Mercado Pago conectado, y desde ese momento la página toma '
      + 'reservas online: el cliente paga la seña al reservar y la plata entra directo a la cuenta. Mientras no '
      + 'esté conectado, la página muestra las canchas, los horarios y los servicios, sin reservas. En la pestaña General se'
      + ' eligen el porcentaje de seña y las horas de cancelación, la ventana en la que el cliente puede cancelar '
      + 'sin cargo.',
    bloques: [
      {
        tipo: 'pasos',
        heading: 'Paso a paso, en Configuración',
        intro:
          'Entrar a Configuración desde el menú de la izquierda. El número marcado en cada captura es el del '
          + 'paso. Al tocar la captura se ve la pantalla completa.',
        pasos: [
          {
            titulo: 'Abrir Cobros',
            texto:
              'En la columna de pestañas de Configuración, tocar Cobros.',
            imagen: {
              src: '/tutoriales/pasos/conectar-mercado-pago/01-cobros',
              alt: 'Pestaña Cobros de Configuración, marcada con el número 1.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/conectar-mercado-pago/zoom-01-cobros', width: 317, height: 119 },
            },
          },
          {
            titulo: 'Tocar Conectar Mercado Pago',
            texto:
              'Si la cuenta no está conectada, Cobros dice Mercado Pago no conectado. Tocar Conectar Mercado '
              + 'Pago: se abre la página de Mercado Pago para autorizar la conexión con la cuenta.',
            imagen: {
              src: '/tutoriales/pasos/conectar-mercado-pago/02-conectar',
              alt: 'Botón Conectar Mercado Pago debajo del estado Mercado Pago no conectado, marcado con el número 2.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/conectar-mercado-pago/zoom-02-conectar', width: 496, height: 283 },
            },
          },
          {
            titulo: 'Mientras tanto, la página se puede ver',
            texto:
              'Sin Mercado Pago conectado, la página avisa que el complejo todavía no toma reservas online. Las '
              + 'canchas, los horarios y los servicios se ven igual.',
          },
          {
            titulo: 'Listo, quedó conectado',
            texto:
              'Después de autorizar, se vuelve a Vibe, que avisa que Mercado Pago quedó conectado. En Cobros '
              + 'aparece Mercado Pago conectado con el ID de la cuenta. Desde ese momento la página toma reservas '
              + 'online y la seña entra directo a la cuenta.',
            imagen: {
              src: '/tutoriales/pasos/conectar-mercado-pago/04-conectado',
              alt: 'Estado Mercado Pago conectado con el ID de la cuenta, marcado con el número 4.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/conectar-mercado-pago/zoom-04-conectado', width: 468, height: 153 },
            },
          },
          {
            titulo: 'Elegir la seña y las horas de cancelación',
            texto:
              'En la pestaña General, el Porcentaje de seña es la parte del turno que se cobra al reservar '
              + 'online. Las Horas de cancelación son las horas antes del turno hasta las que el cliente puede '
              + 'cancelar sin cargo, de 1 a 168.',
            imagen: {
              src: '/tutoriales/pasos/conectar-mercado-pago/05-sena-y-cancelacion',
              alt: 'Campos Porcentaje de seña y Horas de cancelación de la pestaña General, marcados con el número 5.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/conectar-mercado-pago/zoom-05-sena-y-cancelacion', width: 511, height: 167 },
            },
          },
          {
            titulo: 'Guardar los cambios',
            texto:
              'Tocar Guardar cambios. El porcentaje nuevo vale para las reservas que entran desde ese momento.',
            imagen: {
              src: '/tutoriales/pasos/conectar-mercado-pago/06-guardar',
              alt: 'Botón Guardar cambios al final de la pestaña General, marcado con el número 6.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/conectar-mercado-pago/zoom-06-guardar', width: 305, height: 113 },
            },
          },
          {
            titulo: 'Si alguna vez hay que desconectarla',
            texto:
              'En Cobros, tocar Desconectar y confirmar. Si hay reservas próximas que pueden necesitar Mercado '
              + 'Pago para cobrar o devolver una seña, se podrá desconectar cuando hayan pasado.',
            imagen: {
              src: '/tutoriales/pasos/conectar-mercado-pago/07-desconectar',
              alt: 'Botón Desconectar debajo del estado Mercado Pago conectado, marcado con el número 7.',
              width: 1440,
              height: 900,
              recorte: { src: '/tutoriales/pasos/conectar-mercado-pago/zoom-07-desconectar', width: 443, height: 229 },
            },
          },
        ],
      },
      {
        tipo: 'parrafos',
        heading: 'Lo que sigue',
        parrafos: [
          'Cuándo queda disponible la plata de cada seña se elige en la cuenta de Mercado Pago: está en <a '
            + 'href="/tutoriales/plazo-de-acreditacion-mercado-pago">cambiar el plazo de acreditación</a>. Qué pasa'
            + ' con la seña cuando se cancela una reserva está en <a '
            + 'href="/tutoriales/cancelar-una-reserva-y-devolver">cancelar una reserva y devolver la plata</a>, y '
            + 'el resto de la pantalla, en <a href="/tutoriales/configuracion-del-complejo">configuración del '
            + 'complejo</a>.',
        ],
      },
    ],
    faq: [
      {
        question: '¿Cuánto me cuesta conectar Mercado Pago?',
        answer:
          'Usar Vibe es gratis y conectar la cuenta también. Mercado Pago cobra su propia comisión por cada '
          + 'cobro, que depende del plazo de acreditación elegido en la cuenta.',
      },
      {
        question: '¿Qué pasa si cancelo la conexión a mitad de camino?',
        answer:
          'No se conecta nada y Vibe lo avisa. Se puede volver a intentar en cualquier momento desde Cobros, con '
          + 'Conectar Mercado Pago.',
      },
      {
        question: '¿Puedo conectar otra cuenta de Mercado Pago?',
        answer:
          'Mientras haya reservas activas, solo se puede volver a conectar la misma cuenta de antes. Sin reservas'
          + ' activas, se puede conectar otra.',
      },
    ],
    relacionados: ['configuracion-del-complejo', 'plazo-de-acreditacion-mercado-pago', 'cancelar-una-reserva-y-devolver'],
    guia: {
      slug: 'cuanto-cobra-mercadopago-por-una-sena',
      texto: 'Cuánto cobra Mercado Pago por una seña',
    },
  },
];

/* La fecha sale del contenido, igual que en las guías. Las claves se prefijan
   para que un tutorial y una guía con el mismo slug nunca se pisen en el
   registro compartido. */
export const tutoriales: Tutorial[] = contenido.map(t => {
  const { datePublished, ...loQueSeMide } = t;
  return { ...t, dateModified: fechaDeContenido(`tutorial:${t.slug}`, loQueSeMide) };
});
guardarFechas();

export const getTutorial = (slug: string) => tutoriales.find(t => t.slug === slug);

export const getRelacionados = (t: Tutorial) =>
  t.relacionados.map(getTutorial).filter((x): x is Tutorial => Boolean(x));

/** Fecha del tutorial más nuevo, para el índice. */
export const ULTIMA_ACTUALIZACION = tutoriales
  .map(t => t.dateModified)
  .sort()
  .at(-1) ?? '2026-09-16';
