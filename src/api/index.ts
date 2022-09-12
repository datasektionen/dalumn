import { getEnvVariable } from '@/utils';
import { DalumnServer } from './server';
import { setupEnvironment } from './utils';

setupEnvironment();

const port = parseInt(getEnvVariable('PORT', '3000'), 10);
const server = new DalumnServer(port);

server.start();
