import { EmailServiceOptions, IEmailService, IRequestContext } from '@/types';
import { getEnvVariable } from '@/utils';
import { aws } from '../../aws';

export class AWSEmailService implements IEmailService {
  private readonly client: AWS.SES;

  constructor(_context: IRequestContext) {
    this.client = new aws.SES({ apiVersion: '2010-12-01' });
  }

  public async notify(
    options: EmailServiceOptions
  ): Promise<AWS.Request<AWS.SES.Types.SendEmailResponse, AWS.AWSError> | null> {
    if (getEnvVariable('SEND_EMAILS', 'true') === 'true') {
      return this.client.sendEmail({
        Destination: { ToAddresses: options.to, BccAddresses: options.bcc, CcAddresses: options.cc },
        Source: options.sender ? options.sender : getEnvVariable('SENDER_EMAIL_ADDRESS', 'noreply@datasektionen.se'),
        Message: {
          Subject: {
            Data: options.subject,
          },
          Body: {
            Text: {
              Data: options.message,
            },
          },
        },
        ReplyToAddresses: options.replyTo
          ? options.replyTo
          : [getEnvVariable('REPLY_TO_EMAIL_ADDRESS', 'd-sys@datasektionen.se')],
      });
    } else {
      console.debug(
        `Would've sent email(s) with subject: "${options.subject}" to: [${options.to.join(
          ', '
        )}], cc: [${options.cc?.join(', ')}], bcc: [${options.bcc?.join(', ')}]`
      );
      return null;
    }
  }
}
