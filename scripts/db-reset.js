const runCommand = require('./utils/run-command');

const main = async () => {
  if (!(await runCommand('yarn', ['run', 'db-recreate']))) process.exit(1);
  if (!(await runCommand('npx', ['prisma', 'migrate', 'dev']))) process.exit(1);
  if (!(await runCommand('yarn', ['run', 'db-seed']))) process.exit(1);
};

main();
