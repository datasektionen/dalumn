import { UnauthorizedError, uuid } from '@/common';
import { GroupRepository, RoleRepository, UserRepository } from '@/data';
import { IContext } from '@/service';
import { IEmailService, IUser, Permission, Permissions } from '@/types';
import { EmailServiceFactory } from '@/utils';
import { Request, Response } from 'express';

export class Context implements IContext {
  public requestId: string;
  public messenger: IEmailService;

  constructor(private req: Request, private res: Response) {
    this.requestId = req.get('X-Request-Id') ?? uuid();
    this.messenger = EmailServiceFactory.create('aws', this);
  }

  public get repositories(): IContext['repositories'] {
    return {
      group: new GroupRepository(),
      user: new UserRepository(),
      role: new RoleRepository(),
    };
  }

  public get userId() {
    const userId = (this.req.user as IUser)?.id;
    if (!userId) throw new UnauthorizedError();

    return userId;
  }

  public get userVerified() {
    return !!(this.req.user as IUser)?.verified;
  }

  public get userBanned() {
    return !!(this.req.user as IUser)?.banned;
  }

  public get userPermissions() {
    // This field in the cookie is set upon login. See auth-controller for details
    return (this.req.user as any).permissions as Permissions;
  }

  public hasPermission(permission: Permission): boolean {
    return this.userPermissions.includes(permission);
  }
}
