import { IContext } from '@/service/context';
import { INewRole, IRole } from '@/types';
import { checkAtLeastOnePermissionProvided } from './util';

export class CreateRoleService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async create(data: INewRole): Promise<IRole> {
    checkAtLeastOnePermissionProvided(data.permissions);
    return await this.repos.role.create(data);
  }
}
