import { IContext } from '@/service/context';
import { uniq } from 'lodash';

export class VerifyUserService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async verify(ids: string[]): Promise<number> {
    const idSet = uniq(ids);
    return await this.repos.user.verify(idSet);
  }
}
