import { NotFoundError, paginate } from '@/common';
import { IContext } from '@/service/context';
import { PaginatedData, PaginationOptions } from '@/types';
import { Group } from '@prisma/client';

export class GetGroupService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async getMany(options: PaginationOptions<Group>): Promise<PaginatedData<Group>> {
    const data = await this.repos.group.find(options);
    const count = await this.repos.group.count(options);

    return paginate(data, count, options);
  }

  public async getById(id: string): Promise<Group> {
    const group = await this.repos.group.findById(id);
    if (!group) throw new NotFoundError('Group not found');

    return group;
  }
}
