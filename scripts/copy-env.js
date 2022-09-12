const { copy, copyNoReplace } = require('./utils/file-helper');

const paths = [['src/api/.env.defaults', 'src/api/.env']];

const main = async () => {
  if (process.argv.includes('--force')) {
    copyFiles(copy);
  } else {
    copyFiles(copyFiles(copyNoReplace));
  }

  function copyFiles(fn) {
    for (const path of paths) {
      fn(path[0], path[1]);
    }
  }
};

main();
