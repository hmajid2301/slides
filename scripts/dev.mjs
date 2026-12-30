import { spawnSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const { decks } = JSON.parse(readFileSync('data/slide_redirects.json', 'utf8'));
const editions = decks.map(({ new: id }) => {
  const cwd = join('content/slides', id);
  const reveal = existsSync(join(cwd, 'deck.json'));
  return {
    id,
    cwd,
    reveal,
    label: `${id} [${reveal ? 'Reveal.js' : 'Slidev'}]`,
  };
});

function fail(message, status = 1) {
  console.error(message);
  process.exit(status);
}

function run(command, args, cwd) {
  const result = spawnSync(command, args, { cwd, stdio: 'inherit' });
  if (result.error) fail(result.error.message);
  if (result.signal) process.kill(process.pid, result.signal);
  if (result.status) process.exit(result.status);
}

const id = process.env.DECK;
let deck;
if (id) {
  deck = editions.find((edition) => edition.id === id);
  if (!deck) fail(`Unknown deck: ${id}. Run task dev to pick a deck.`);
} else {
  if (!process.stdin.isTTY)
    fail('Set DECK=<topic>/<edition> without a terminal.');
  const result = spawnSync(
    'gum',
    [
      'filter',
      '--header',
      'Select a presentation',
      ...editions.map(({ label }) => label),
    ],
    { encoding: 'utf8', stdio: ['inherit', 'pipe', 'inherit'] },
  );
  if (result.error) fail(result.error.message);
  if (result.status === 130 || result.signal === 'SIGINT') process.exit(0);
  if (result.status !== 0) fail('Deck picker failed.', result.status ?? 1);
  if (!result.stdout.trim()) process.exit(0);
  deck = editions.find(({ label }) => label === result.stdout.trim());
  if (!deck) fail('Unknown deck selected.');
}

if (deck.reveal) {
  run('pnpm', ['install', '--frozen-lockfile']);
  run('sh', ['scripts/fetch-fonts.sh']);
  run(process.execPath, ['scripts/build.mjs', deck.id]);
  console.log(`Preview: http://127.0.0.1:1313/${deck.id}/`);
  run('miniserve', [
    '.preview',
    '--index',
    'index.html',
    '--interfaces',
    '127.0.0.1',
    '--port',
    '1313',
  ]);
} else {
  run('pnpm', ['install', '--frozen-lockfile'], deck.cwd);
  run('pnpm', ['dev'], deck.cwd);
}
