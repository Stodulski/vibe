/**
 * Topic groups for the guides and tutorials indexes, and the anchor ids of a guide's
 * table of contents.
 *
 * The topic lives here, as a slug -> group map, and not as a field on each entry: the
 * guide and tutorial dates are hashed from the entry's content (see fecha-de-contenido.ts),
 * so a new field there would move every "Actualizado el" without the text changing.
 *
 * `agrupar` throws when an entry is in no group or in two, so a new guide cannot ship
 * without a topic and cannot be listed twice.
 */

export type Tema = { titulo: string; slugs: string[] };

export const TEMAS_GUIAS: Tema[] = [
  {
    titulo: 'Comparaciones',
    slugs: [
      'vibe-o-turnito-para-un-complejo-de-canchas',
      'vibe-o-canchafija-en-que-se-diferencian',
      'vibe-o-atc-sports-en-que-se-diferencian',
      'vibe-o-playtomic-en-que-se-diferencian',
    ],
  },
  {
    titulo: 'Costos y cobros',
    slugs: [
      'cuanto-cobra-mercadopago-por-una-sena',
      'cuanto-cuesta-un-sistema-de-reservas-para-canchas',
      'como-cobrar-la-sena-online-y-evitar-ausencias',
    ],
  },
  {
    titulo: 'Por deporte',
    slugs: [
      'software-para-canchas-de-padel',
      'software-para-canchas-de-futbol-5',
      'software-para-canchas-de-tenis',
    ],
  },
  {
    titulo: 'Gestión del complejo',
    slugs: [
      'como-llenar-los-horarios-vacios-de-un-complejo',
      'como-organizar-un-torneo-de-padel',
      'que-es-una-cancha-abierta-en-padel',
    ],
  },
];

export const TEMAS_TUTORIALES: Tema[] = [
  {
    titulo: 'Reservas',
    slugs: [
      'grilla-de-reservas',
      'turnos-fijos',
      'cobrar-una-reserva-en-el-mostrador',
      'asistencia-de-cada-turno',
      'cancelar-una-reserva-y-devolver',
    ],
  },
  {
    titulo: 'Caja y ventas',
    slugs: [
      'abrir-y-cerrar-la-caja',
      'ingresos-egresos-y-anulaciones',
      'vender-desde-el-mostrador',
      'productos-y-stock',
    ],
  },
  {
    titulo: 'Clientes',
    slugs: ['base-de-clientes', 'bloquear-un-cliente'],
  },
  {
    titulo: 'Eventos',
    slugs: ['canchas-abiertas', 'torneos'],
  },
  {
    titulo: 'Panel y reportes',
    slugs: ['panel-de-control', 'reportes-de-facturacion'],
  },
  {
    titulo: 'Configuración y Mercado Pago',
    slugs: [
      'configuracion-del-complejo',
      'conectar-mercado-pago',
      'plazo-de-acreditacion-mercado-pago',
      'precios-por-horario',
      'agregar-y-editar-canchas',
      'perfil-del-complejo-y-link-publico',
    ],
  },
];

/** The entries of each topic, in the topic's order. Every entry must be in exactly one topic. */
export function agrupar<T extends { slug: string }>(
  entradas: readonly T[],
  temas: readonly Tema[],
): Array<{ titulo: string; entradas: T[] }> {
  const porSlug = new Map(entradas.map(e => [e.slug, e]));
  const vistos = new Set<string>();
  const grupos = temas.map(tema => ({
    titulo: tema.titulo,
    entradas: tema.slugs.map(slug => {
      const entrada = porSlug.get(slug);
      if (!entrada) throw new Error(`temas: "${slug}" (${tema.titulo}) no existe`);
      if (vistos.has(slug)) throw new Error(`temas: "${slug}" esta en mas de un tema`);
      vistos.add(slug);
      return entrada;
    }),
  }));
  const sueltas = entradas.filter(e => !vistos.has(e.slug)).map(e => e.slug);
  if (sueltas.length > 0) throw new Error(`temas: sin tema: ${sueltas.join(', ')}`);
  return grupos;
}

/** A stable, URL-safe id from a heading: no accents, lowercase, words joined by hyphens. */
export function anclaDe(texto: string): string {
  return texto
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 60)
    .replace(/-+$/g, '') || 'seccion';
}

/** One id per heading, in order; a repeat gets "-2", "-3"; none collides with `reservados`. */
export function anclas(headings: readonly string[], reservados: readonly string[] = []): string[] {
  const usados = new Set(reservados);
  return headings.map(h => {
    const base = anclaDe(h);
    let id = base;
    for (let n = 2; usados.has(id); n++) id = `${base}-${n}`;
    usados.add(id);
    return id;
  });
}
