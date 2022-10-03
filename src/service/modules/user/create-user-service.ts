import { IContext } from '@/service/context';
import { INewUser } from '@/types';
import { User } from '@prisma/client';

export class CreateUserService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async create(data: INewUser): Promise<User> {
    return await this.repos.user.create(data);
  }

  public async findOrCreate(googleId: string, data: INewUser): Promise<User> {
    const exists = await this.repos.user.findWithGoogleId(googleId);
    if (exists) {
      return exists;
    } else {
      return await this.repos.user.create(data);
    }
  }
}
