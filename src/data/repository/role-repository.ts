import { PaginationOptions } from '@/types';
import { Prisma, Role } from '@prisma/client';
import prisma from '../prisma/client';
import { catchErrors } from '../utils';

export class RoleRepository {
  public count = async ({ where }: Pick<PaginationOptions<Role>, 'where'>) => {
    return catchErrors(async () => {
      // Important to only pass "where".
      // TODO: Make this generic/abstract this someway
      return await prisma.role.count({ where: { ...where, permissions: undefined } });
    });
  };

  public getAll = async () => {
    return catchErrors(async () => {
      return await prisma.group.findMany();
    });
  };

  public exists = async (id: string): Promise<boolean> => {
    return catchErrors(async () => {
      return !!(await prisma.role.findUnique({ where: { id } }));
    });
  };

  public find = async (options: PaginationOptions<Role>): Promise<Role[]> => {
    return catchErrors(async () => {
      return await prisma.role.findMany({ ...options, where: { ...options.where, permissions: undefined } });
    });
  };

  public create = async (data: Prisma.RoleCreateInput) => {
    return catchErrors(async () => {
      return await prisma.role.create({ data });
    });
  };

  public update = async (data: Prisma.RoleUpdateInput, where: Prisma.GroupWhereUniqueInput) => {
    return catchErrors(async () => {
      return await prisma.role.update({ data, where });
    });
  };

  public remove = async (where: Prisma.RoleDeleteArgs['where']) => {
    return catchErrors(async () => {
      return await prisma.role.delete({ where });
    });
  };
}
