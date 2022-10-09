import { ALL_PERMISSIONS, PermissionsEnum } from '@/types';
import { Prisma, PrismaClient } from '@prisma/client';
const prisma = new PrismaClient();

const data: Prisma.RoleCreateInput[] = [
  {
    name: 'Admin',
    description: 'Har alla rättigheter',
    permissions: ALL_PERMISSIONS,
  },
  {
    name: 'Gruppskapare',
    permissions: [PermissionsEnum.GroupCreate],
  },
];

async function main() {
  await prisma.role.createMany({ data });
}

main()
  .then(async () => await prisma.$disconnect())
  .catch(async (e) => {
    console.error(e);
    await prisma.$disconnect();
    process.exit(1);
  });
