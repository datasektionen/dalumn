import { NotFoundError } from '@/common';
import { IContext } from '@/service/context';

export class UpdateUserService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async setRole(userId: string, roleId: string) {
    const [roleExists, userExists] = await Promise.all([
      await this.repos.role.exists(roleId),
      await this.repos.user.exists(userId),
    ]);

    if (!userExists) throw new NotFoundError("User doesn't exist.");
    if (!roleExists) throw new NotFoundError("Role doesn't exist.");

    return await this.repos.user.setRole(userId, roleId);
  }

  public async clearRole(userId: string) {
    return await this.repos.user.clearRole(userId);
  }
}
