import { IContext } from '@/service/context';
import { PERMISSIONS } from '@/types';

export class GetPermissionsService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async getAll() {
    return PERMISSIONS;
  }
}
