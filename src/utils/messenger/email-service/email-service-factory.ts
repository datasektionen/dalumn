import { IEmailService, IRequestContext } from '@/types';
import { AWSEmailService } from './aws-email-service';

type EmailServiceTypes = 'aws';

export class EmailServiceFactory {
  public static create(type: EmailServiceTypes, context: IRequestContext): IEmailService {
    switch (type) {
      case 'aws':
        return new AWSEmailService(context);

      default:
        throw new Error(`Unknown EmailService type: ${type}`);
    }
  }
}
