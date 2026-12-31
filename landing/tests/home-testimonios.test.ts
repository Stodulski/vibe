/* Los testimonios solo salen publicados completos y con permiso explícito.
   Run with `pnpm test:unit`. */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { publicables, type Testimonio } from '../src/data/testimonios.ts';

const completo: Testimonio = {
  nombre: 'Nombre', complejo: 'Complejo', frase: 'Frase', foto: '/foto.webp', permiso: true,
};

test('una lista vacía no publica nada', () => {
  assert.deepEqual(publicables([]), []);
});

test('sin permiso explícito no se publica', () => {
  assert.deepEqual(publicables([{ ...completo, permiso: false }]), []);
});

test('con un campo vacío no se publica', () => {
  for (const campo of ['nombre', 'complejo', 'frase', 'foto'] as const) {
    assert.deepEqual(publicables([{ ...completo, [campo]: '  ' }]), [], campo);
  }
});

test('completo y con permiso se publica', () => {
  assert.deepEqual(publicables([completo]), [completo]);
});
