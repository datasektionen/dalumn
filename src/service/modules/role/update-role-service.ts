import { BadRequestError } from '@/common';
import { IContext } from '@/service/context';
import { IPartialUpdateRole, IRole, IUpdateRole } from '@/types';
import { allValuesUndefined } from '@/utils';
import { checkAtLeastOnePermissionProvided } from './util';

export class UpdateRoleService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  // PUT, all fields required
  public async update(id: string, data: IUpdateRole): Promise<IRole> {
    checkAtLeastOnePermissionProvided(data.permissions);
    return await this.repos.role.update(data, { id });
  }

  // PATCH, optional fields
  public async patch(id: string, data: IPartialUpdateRole): Promise<IRole> {
    const { permissions } = data;
    if (allValuesUndefined(data)) {
      throw new BadRequestError(`At least one of "name", "description" or "permissions" is required.`);
    }
    if (permissions) {
      checkAtLeastOnePermissionProvided(permissions);
    }
    return await this.repos.role.update(data, { id });
  }
}
