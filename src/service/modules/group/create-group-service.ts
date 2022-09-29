import { ConflictError } from '@/common';
import { IContext } from '@/service/context';
import { INewGroup } from '@/types';
import { Group } from '@prisma/client';

export class CreateGroupService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async create(data: INewGroup): Promise<Group> {
    if (await this.exists(data.name)) throw new ConflictError('Group with that name already exists.');
    return await this.repos.group.create(data);
  }

  private async exists(name: string): Promise<boolean> {
    return !!(await this.repos.group.findByName(name));
  }
}
