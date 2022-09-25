const runCommand = require('./utils/run-command');
const sleep = require('./utils/sleep');

const main = async () => {
  if (!(await runCommand('npm', ['run', 'dc', 'up', '--', '-d', 'postgres']))) process.exit(1);
  console.log('Waiting for 10 seconds...');
  await sleep(10000);
  if (!(await runCommand('npm', ['run', 'dc', 'up', '--', '-d', 'pgadmin']))) process.exit(1);
};

main();
