import { getEnvVariable } from '@/utils';
import { Prisma, PrismaClient } from '@prisma/client';

// Prevent multiple instances when hot reloading
// https://www.prisma.io/docs/guides/performance-and-optimization/connection-management#prevent-hot-reloading-from-creating-new-instances-of-prismaclient

interface CustomNodeJsGlobal {
  prisma: PrismaClient;
}

declare const global: CustomNodeJsGlobal;

const prisma = global.prisma || new PrismaClient();

if (getEnvVariable('NODE_ENV') === 'development') global.prisma = prisma;

export default prisma;
