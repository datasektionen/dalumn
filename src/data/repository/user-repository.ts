import { PaginationOptions } from '@/types';
import { Prisma, User } from '@prisma/client';
import prisma from '../prisma/client';
import { catchErrors } from '../utils';

export class UserRepository {
  public count = async ({ where }: Pick<PaginationOptions<User>, 'where'>) => {
    return catchErrors(async () => {
      // Important to only pass "where".
      // TODO: Make this generic/abstract this someway
      return await prisma.user.count({ where });
    });
  };

  public verify = async (ids: string[]): Promise<number> => {
    return catchErrors(async () => {
      const result = await prisma.user.updateMany({
        data: {
          verified: true,
        },
        where: {
          OR: ids.map((id) => ({ id })),
          verified: false, // Only update unverified users
        },
      });

      return result.count;
    });
  };

  public setBanned = async (ids: string[], state: boolean): Promise<number> => {
    return catchErrors(async () => {
      const result = await prisma.user.updateMany({
        data: {
          banned: state,
        },
        where: {
          OR: ids.map((id) => ({ id })),
          banned: !state, // Only update !state users
        },
      });

      return result.count;
    });
  };

  public create = async (data: Prisma.UserCreateInput) => {
    return catchErrors(async () => {
      return await prisma.user.create({
        data,
        include: { Role: true },
      });
    });
  };

  public findWithGoogleId = async (googleId: string) => {
    return catchErrors(async () => {
      return await prisma.user.findUnique({ where: { googleId }, include: { Role: true } });
    });
  };

  public exists = async (id: string): Promise<boolean> => {
    return catchErrors(async () => {
      return !!(await prisma.user.findUnique({ where: { id } }));
    });
  };

  public findById = async (id: string) => {
    return catchErrors(async () => {
      return await prisma.user.findUnique({ where: { id }, include: { Role: true } });
    });
  };

  public find = async (options: PaginationOptions<User>): Promise<User[]> => {
    return catchErrors(async () => {
      return await prisma.user.findMany(options);
    });
  };

  public setRole = async (userId: string, roleId: string) => {
    return catchErrors(async () => {
      return await prisma.user.update({ where: { id: userId }, data: { Role: { connect: { id: roleId } } } });
    });
  };

  public clearRole = async (userId: string) => {
    return catchErrors(async () => {
      return await prisma.user.update({ where: { id: userId }, data: { Role: { disconnect: true } } });
    });
  };
}
