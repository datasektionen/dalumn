import { IContext } from '@/service/context';

export class DeleteRoleService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async delete(id: string): Promise<void> {
    // catchErrors in the repo throws a 404 if id is not present
    await this.repos.role.remove({ id });
  }
}
