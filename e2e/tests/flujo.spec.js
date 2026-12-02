// by FR · FRPROGRAMITY
const { test, expect } = require('@playwright/test');

test('la landing carga y muestra el escáner', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByText('ShieldScan').first()).toBeVisible();
});

test('rutas principales y legal responden', async ({ page }) => {
  for (const ruta of ['/#/precios', '/#/acceso', '/#/legal/terminos', '/#/legal/privacidad']) {
    const res = await page.goto(ruta);
    expect(res.status()).toBeLessThan(400);
  }
});

test('el registro exige aceptar los términos', async ({ page }) => {
  await page.goto('/#/registro');
  await expect(page.getByText('Acepto los Términos y la Política de Privacidad')).toBeVisible();
});

test('la web aplica cabeceras de seguridad', async ({ request }) => {
  const res = await request.get('/');
  const h = res.headers();
  expect(h['strict-transport-security'] || '').toContain('max-age');
  expect(h['x-content-type-options']).toBe('nosniff');
});
