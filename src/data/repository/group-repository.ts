import { PaginationOptions } from '@/types';
import { Group, Prisma } from '@prisma/client';
import prisma from '../prisma/client';
import { catchErrors } from '../utils';

export class GroupRepository {
  public count = async ({ where }: Pick<PaginationOptions<Group>, 'where'>) => {
    return catchErrors(async () => {
      // Important to only pass "where".
      // TODO: Make this generic/abstract this someway
      return await prisma.group.count({ where });
    });
  };

  public getAll = async () => {
    return catchErrors(async () => {
      return await prisma.group.findMany();
    });
  };

  public find = async (options: PaginationOptions<Group>): Promise<Group[]> => {
    return catchErrors(async () => {
      return await prisma.group.findMany(options);
    });
  };

  public findById = async (id: string) => {
    return catchErrors(async () => {
      return await prisma.group.findUnique({ where: { id } });
    });
  };

  public findByName = async (name: string) => {
    return catchErrors(async () => {
      return await prisma.group.findUnique({ where: { name } });
    });
  };

  public create = async (data: Prisma.GroupCreateInput) => {
    return catchErrors(async () => {
      return await prisma.group.create({ data });
    });
  };

  public update = async (data: Prisma.GroupUpdateInput, where: Prisma.GroupWhereUniqueInput) => {
    return catchErrors(async () => {
      return await prisma.group.update({ data, where });
    });
  };

  public remove = async (where: Prisma.GroupDeleteArgs['where']) => {
    return catchErrors(async () => {
      return await prisma.group.delete({ where });
    });
  };
}
