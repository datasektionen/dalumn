import { getEnvVariable, isDevelopment, isProduction, setupAWS } from '@/utils';
import dotenv from 'dotenv';
import path from 'path';

export const setupEnvironment = (environment?: string) => {
  let envFile = '.env';

  if (environment) {
    envFile += `.${environment}`;
    console.log(`Using env file ${envFile}`);
  }

  const envPath = path.resolve(__dirname, '..', envFile);
  console.log(`Loading environment variables from "${envPath}"`);
  dotenv.config({ path: envPath, debug: true });

  console.log(`NODE_ENV: ${getEnvVariable('NODE_ENV')}`);

  if (isDevelopment()) console.log('Development environment detected');
  if (isProduction()) console.log('Production environment detected');

  setupAWS();

  // TODO: Db connection?
};
