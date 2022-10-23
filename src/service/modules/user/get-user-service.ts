import { paginate } from '@/common';
import { IContext } from '@/service/context';
import { IUser, PaginatedData, PaginationOptions } from '@/types';

export class GetUserService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async findById(id: string) {
    return await this.repos.user.findById(id);
  }

  public async getMany(options: PaginationOptions<IUser>): Promise<PaginatedData<IUser>> {
    const data = await this.repos.user.find(options);
    const count = await this.repos.user.count(options);

    if (this.context.hasPermission('user.verify')) {
    }

    if (!this.context.hasPermission('user.ban')) {
    }

    return paginate(data, count, options);
  }
}
