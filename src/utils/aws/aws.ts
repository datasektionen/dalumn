import AWS from 'aws-sdk';
import { getEnvVariable } from '../env';

export const setupAWS = () => {
  AWS.config.update({
    region: getEnvVariable('AWS_REGION', 'eu-west-1'),
    credentials: {
      accessKeyId: getEnvVariable('AWS_ACCESS_KEY_ID'),
      secretAccessKey: getEnvVariable('AWS_SECRET_ACCESS_KEY'),
    },
  });
};

export const aws = {
  SES: AWS.SES,
};
