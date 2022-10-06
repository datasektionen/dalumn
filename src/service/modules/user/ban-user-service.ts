import { IContext } from '@/service/context';
import { uniq } from 'lodash';

export class BanUserService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async ban(ids: string[]): Promise<number> {
    const idSet = uniq(ids);
    return await this.repos.user.setBanned(idSet, true);
  }

  public async unban(ids: string[]): Promise<number> {
    const idSet = uniq(ids);
    return await this.repos.user.setBanned(idSet, false);
  }
}
