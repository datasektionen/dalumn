import { uuid } from '@/common';
import { GroupRepository } from '@/data';
import { IContext } from '@/service';
import { IEmailService } from '@/types';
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
    };
  }
}
