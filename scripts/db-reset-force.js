const runCommand = require('./utils/run-command');
const sleep = require('./utils/sleep');

const main = async () => {
  await runCommand('docker', ['rm', '-f', 'dalumn-pg', 'dalumn-pgadmin']);
  if (!(await runCommand('npm', ['run', 'dc', 'up', '--', '-d', 'postgres']))) process.exit(1);
  console.log('Waiting for 10 seconds...');
  await sleep(10000);

  if (!(await runCommand('npm', ['run', 'db-reset']))) process.exit(1);
  if (!(await runCommand('npm', ['run', 'dc', 'up', '--', '-d', 'pgadmin']))) process.exit(1);
};

main();
