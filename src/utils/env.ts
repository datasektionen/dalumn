import { ConfigurationError } from '@/common';
import { EnvVariable } from '@/types';

export const getEnvVariable = (name: EnvVariable, defaultValue?: string): string => {
  const value = process.env[name];
  if (!value) {
    if (defaultValue) {
      console.debug(`Requested non-existant env variable ${name}, using default value: ${defaultValue}`);
      return defaultValue;
    }

    throw new ConfigurationError(`Environment variable ${name} is not defined.`);
  }
  return value;
};

export const isDevelopment = () => getEnvVariable('NODE_ENV') === 'development';
export const isProduction = () => getEnvVariable('NODE_ENV') === 'production';
