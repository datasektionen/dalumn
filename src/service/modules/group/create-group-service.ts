import { ConflictError } from '@/common';
import { IContext } from '@/service/context';
import { IGroup, INewGroup } from '@/types';

export class CreateGroupService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async create(data: INewGroup): Promise<IGroup> {
    if (await this.exists(data.name)) throw new ConflictError('Group with that name already exists.');
    return await this.repos.group.create(data);
  }

  private async exists(name: string): Promise<boolean> {
    return !!(await this.repos.group.findByName(name));
  }
}
