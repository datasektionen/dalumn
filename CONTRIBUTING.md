
# Commits
Commits follow the [@commitlint/config-conventional convention](https://github.com/conventional-changelog/commitlint/tree/master/@commitlint/config-conventional#type-enum)

Allowed types:
- build
- chore
- ci
- docs
- feat
- fix
- perf
- refactor
- revert
- style
- test

Examples:

`feat: add exploading kittens`

# Migrations
## Create a migration

1. Edit [schema.prisma](src/data/prisma/schema.prisma)
2. Run `yarn db-migration-create <name>`
   For example: `yarn db-migration-create add_groups`
