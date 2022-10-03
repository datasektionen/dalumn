import { IContext } from '@/service/context';
import { User } from '@prisma/client';

export class GetUserService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async findById(id: string): Promise<User | null> {
    return await this.repos.user.findById(id);
  }
}
