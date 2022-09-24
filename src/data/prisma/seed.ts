import { exec } from 'child_process';
import fs from 'fs';

const files = fs.readdirSync(`${__dirname}/seeds`);
const seeds = files.filter((f) => f.endsWith('.ts'));

for (const seed of seeds) {
  console.debug(`Running seed ${seed}`);
  // TODO: Perhaps execSync?
  exec(`npx ts-node ${__dirname}/seeds/${seed}`);
}

// TODO: seed-clean
