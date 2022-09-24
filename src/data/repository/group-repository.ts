import { Group, Prisma } from '@prisma/client';
import prisma from '../prisma/client';
import { catchErrors } from '../utils';

export class GroupRepository {
  public find = async (filter?: Prisma.GroupWhereInput): Promise<Group[]> => {
    return catchErrors(async () => {
      return await prisma.group.findMany({ where: filter });
    });
  };

  public findById = async (id: string) => {
    return catchErrors(async () => {
      return await prisma.group.findUnique({ where: { id } });
    });
  };
}
