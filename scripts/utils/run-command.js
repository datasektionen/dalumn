const cp = require('child_process');

module.exports = (command, params, cwd) => {
  return new Promise((resolve, reject) => {
    const child = spawnProcess(command, params, cwd);

    child.stdout.setEncoding('utf-8');
    child.stdout.on('data', console.log);
    child.stderr.setEncoding('utf-8');
    child.stderr.on('data', console.error);
    child.on('close', (exitCode) => resolve(exitCode === 0));
  });
};

const spawnProcess = (command, params, cwd) => {
  return cp.spawn(command, params, { cwd });
};
