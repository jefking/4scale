import { getRequestListener } from '@hono/node-server';
import { Hono } from 'hono';
import { execFileSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { cp, readdir } from 'node:fs/promises';
import { createServer } from 'node:http';
import { basename, join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const [, , sourceDir, workDir] = process.argv;
const app = new Hono();
const entries = await readdir(sourceDir, { withFileTypes: true });
let loaded = 0;

for (const entry of entries) {
  if (!entry.isDirectory() || !/^[a-z0-9][a-z0-9-]*$/.test(entry.name)) continue;

  try {
    const staged = resolve(workDir, entry.name);
    await cp(join(sourceDir, entry.name), staged, {
      recursive: true,
      filter: (path) => basename(path) !== 'node_modules',
    });
    if (existsSync(join(staged, 'package.json'))) {
      execFileSync('npm', ['ci', '--omit=dev', '--no-audit', '--no-fund'], {
        cwd: staged,
        stdio: 'inherit',
      });
    }
    const { default: handler } = await import(pathToFileURL(join(staged, 'index.mjs')).href);
    if (typeof handler !== 'function') throw new TypeError('index.mjs must export a default function');

    app.all(`/apps/${entry.name}`, (context) => handler(context.req.raw));
    loaded++;
  } catch (error) {
    throw new Error(`Failed to load app "${entry.name}"`, { cause: error });
  }
}

createServer(getRequestListener(app.fetch, { overrideGlobalObjects: false }))
  .listen(join(workDir, 'worker.sock'), () => console.log(`Node worker ready with ${loaded} apps`));
