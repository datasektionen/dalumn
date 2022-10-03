import { ConflictError } from '@/common';
import { IContext } from '@/service/context';
import { IGroup, IUpdateGroup } from '@/types';

export class UpdateGroupService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async update(id: string, data: IUpdateGroup): Promise<IGroup> {
    const matching = await this.repos.group.findByName(data.name);
    if (!!matching && matching.id !== id) throw new ConflictError('Group with that name already exists.');

    return await this.repos.group.update(data, { id });
  }
}
