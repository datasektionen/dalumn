const fs = require('fs');

module.exports = {
  copy(source, target) {
    fs.copyFileSync(source, target);
  },
  copyNoReplace(source, target) {
    if (!fs.existsSync(target)) {
      this.copy(source, target);
    }
  },
};
