import { Group, Prisma, PrismaClient } from '@prisma/client';
const prisma = new PrismaClient();

const data: Prisma.GroupCreateInput[] = [
  { id: 'e42d2a74-2043-4d08-872d-b9c2d73e43d8', name: 'IOR', bio: 'Medlemmar av Informationsorganet' },
  {
    id: '18e40cc2-6bb4-427a-8e8d-a4da7baee2ff',
    name: 'Mottagningen 2017',
    bio: 'Personer (personal & nØllan) som var med i mottagningen 2017',
    createdAt: new Date(1654768800000),
    updatedAt: new Date(1654768800000),
  },
];

async function main() {
  const a = await prisma.group.createMany({ data });
  console.log(a);
}

main()
  .then(async () => await prisma.$disconnect())
  .catch(async (e) => {
    console.error(e);
    await prisma.$disconnect();
    process.exit(1);
  });
