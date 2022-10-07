import { paginate } from '@/common';
import { IContext } from '@/service/context';
import { IRole, PaginatedData, PaginationOptions } from '@/types';

export class GetRoleService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async getMany(options: PaginationOptions<IRole>): Promise<PaginatedData<IRole>> {
    const data = await this.repos.role.find(options);
    const count = await this.repos.role.count(options);

    return paginate(data, count, options);
  }
}
