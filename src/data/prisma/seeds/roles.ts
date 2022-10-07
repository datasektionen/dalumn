import { PERMISSIONS, PERMISSION_KEYS } from '@/types';
import { Prisma, PrismaClient } from '@prisma/client';
const prisma = new PrismaClient();

const data: Prisma.RoleCreateInput[] = [
  {
    name: 'Admin',
    description: 'Har alla rättigheter',
    permissions: PERMISSIONS,
  },
  {
    name: 'Gruppskapare',
    permissions: [PERMISSION_KEYS.GroupCreate],
  },
  {
    name: 'Medlem',
    permissions: [],
  },
];

async function main() {
  const a = await prisma.role.createMany({ data });
}

main()
  .then(async () => await prisma.$disconnect())
  .catch(async (e) => {
    console.error(e);
    await prisma.$disconnect();
    process.exit(1);
  });
