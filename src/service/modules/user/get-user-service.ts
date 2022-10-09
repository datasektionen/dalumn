import { IContext } from '@/service/context';

export class GetUserService {
  private repos: IContext['repositories'];

  constructor(private context: IContext) {
    this.repos = context.repositories;
  }

  public async findById(id: string) {
    return await this.repos.user.findById(id);
  }
}
