import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { after, before, test } from 'node:test';
import { fileURLToPath } from 'node:url';

let React;
let renderToStaticMarkup;
let components;
let server;

before(async () => {
  React = (await import('react')).default;
  ({ renderToStaticMarkup } = await import('react-dom/server'));

  const { createServer } = await import('vite');
  const root = fileURLToPath(new URL('..', import.meta.url));
  server = await createServer({
    root,
    configFile: fileURLToPath(new URL('../vite.config.ts', import.meta.url)),
    appType: 'custom',
    logLevel: 'error',
    server: { middlewareMode: true, hmr: false, watch: null },
  });

  const names = ['App', 'Header', 'Demo', 'FAQ', 'Footer'];
  components = Object.fromEntries(
    await Promise.all(
      names.map(async (name) => {
        const path = name === 'App' ? '/src/App.tsx' : `/src/components/${name}.tsx`;
        const mod = await server.ssrLoadModule(path);
        return [name, mod[name] ?? mod.default];
      }),
    ),
  );

  for (const [name, component] of Object.entries(components)) {
    assert.equal(typeof component, 'function', `${name} should be a component`);
  }
});

after(async () => {
  await server?.close();
});

const render = (name) => renderToStaticMarkup(React.createElement(components[name]));

test('App renders every top-level section, including the real demo', () => {
  const html = render('App');

  for (const id of ['main-content', 'demo', 'install', 'ci', 'security']) {
    assert.ok(html.includes(`id="${id}"`), `missing #${id}`);
  }
  assert.ok(html.includes('src="/tui.gif"'), 'demo GIF is not embedded');
  assert.ok(
    html.includes('go install github.com/dheeraj080/PostBoy/cmd/postboy@latest'),
    'install command is missing',
  );

  const ids = [...html.matchAll(/ id="([^"]+)"/g)].map((match) => match[1]);
  assert.equal(new Set(ids).size, ids.length, 'duplicate element ids in the page');
});

test('Header links to every primary section on desktop and mobile', () => {
  const html = render('Header');

  for (const href of ['#features', '#quickstart', '#ci', '#security', '#install']) {
    assert.ok(html.includes(`href="${href}"`), `missing ${href}`);
  }
  assert.ok(html.includes('aria-label="Toggle navigation menu"'));
  assert.ok(html.includes('aria-label="Main Navigation"'));
});

test('Demo credits the VHS tape and embeds the generated recording', () => {
  const html = render('Demo');

  assert.ok(html.includes('src="/tui.gif"'));
  assert.ok(html.includes('width="1120" height="800"'));
  assert.ok(html.includes('alt="PostBoy sending a POST request with a JSON body'));
  assert.ok(html.includes('https://github.com/dheeraj080/PostBoy/blob/main/tui.tape'));
});

test('FAQ starts with one answer expanded and names all topics', () => {
  const html = render('FAQ');

  assert.equal((html.match(/aria-expanded="true"/g) ?? []).length, 1);
  for (const question of [
    'How are secrets stored?',
    'Can I import Postman collections?',
    'Can I import curl commands?',
    'Can I run collections without the TUI?',
    'Which platforms are supported?',
    'Does PostBoy support WebSockets or gRPC?',
  ]) {
    assert.ok(html.includes(question), `missing FAQ: ${question}`);
  }
});

test('Footer links to the repository and states the privacy promise', () => {
  const html = render('Footer');

  assert.ok(html.includes('https://github.com/dheeraj080/PostBoy/blob/main/LICENSE'));
  assert.ok(html.includes('No telemetry · No trackers · Open Source'));
  assert.equal((html.match(/aria-label="Footer Navigation"/g) ?? []).length, 1);
});

test('the generated GIF is a real GIF asset', () => {
  const gif = readFileSync(new URL('../public/tui.gif', import.meta.url));

  assert.ok(gif.length > 10_000, 'GIF looks empty');
  assert.equal(gif.subarray(0, 3).toString('ascii'), 'GIF');
});
