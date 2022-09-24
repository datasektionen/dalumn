import { NotFoundError } from '@/common';
import { IContext } from '@/service/context';
import { Group } from '@prisma/client';

export class GetGroupService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async getMany() {
    return await this.repos.group.find();
  }

  public async get(id: string): Promise<Group> {
    const group = await this.repos.group.findById(id);
    if (!group) throw new NotFoundError('Group not found');

    return group;
  }
}
