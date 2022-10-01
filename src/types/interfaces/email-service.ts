export type EmailServiceOptions = {
  subject: string;
  message: string;
  // html?: string;
  sender?: string;
  to: string[];
  cc?: string[];
  bcc?: string[];
  replyTo?: string[];
};

export interface IEmailService {
  /**
   * Sends emails.
   *
   * - Should not send emails if SEND_EMAILS environment variable is set to false.
   * - Should set "sender" field to SENDER_EMAIL_ADDRESS if provided, else default to noreply@datasektionen.se
   * - Should set "replyTo" field to REPLY_TO_EMAIL_ADDRESS if provided, else default to dalumn@datasektionen.se
   */
  notify(options: EmailServiceOptions): Promise<any | null>;
}
