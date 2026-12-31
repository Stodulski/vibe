/**
 * Testimonios de complejos para la home.
 *
 * La lista empieza vacía y así no se publica nada. Solo entran testimonios
 * reales, y cada uno necesita `permiso: true`, que se marca cuando la persona
 * autorizó publicar su nombre, su complejo, su frase y su foto.
 */

export type Testimonio = {
  nombre: string;
  complejo: string;
  frase: string;
  /** Ruta de la foto dentro de public/, por ejemplo "/testimonios/x.webp". */
  foto: string;
  permiso: boolean;
};

export const testimonios: Testimonio[] = [];

/** Los que se pueden publicar: con permiso y sin campos vacíos. */
export const publicables = (lista: Testimonio[]) =>
  lista.filter(t => t.permiso === true && [t.nombre, t.complejo, t.frase, t.foto].every(v => v.trim() !== ''));
