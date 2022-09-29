import { getEnvVariable, isDevelopment } from '@/utils';
import cors from 'cors';
import express, { Application } from 'express';
import * as OpenApiValidator from 'express-openapi-validator';
import { Server } from 'http';
import swaggerUi from 'swagger-ui-express';
import { contextMiddleware, setContextMiddleware } from './middleware/context-middlware';
import { errorMiddleware } from './middleware/error-middleware';
import OpenApiDocument from './openapi.json';
import { AuthController, GroupController } from './resources';

export class DalumnServer {
  private port: number;
  private express: Application;
  private server?: Server;
  private ready?: boolean;
  private root: string;

  constructor(port?: number) {
    this.port = port ?? 3000;
    this.root = getEnvVariable('API_ROOT', '/');
    this.express = express();
  }

  public start() {
    this.setup();

    this.server = this.express.listen(this.port);

    console.log(`Server running at port ${this.port}`);

    this.ready = true;
  }

  private setup() {
    this.setupMiddleware();
    this.setupRoutes();
    this.setupErrorHandler();
  }

  private setupMiddleware() {
    console.log('Applying middlewares');

    this.express.use(
      cors({
        origin: isDevelopment() ? '*' : getEnvVariable('FRONTEND_URL'),
      })
    );

    this.express.use(contextMiddleware());
    this.express.use(setContextMiddleware());

    this.express.use(express.json());

    // Docs
    this.express.use('/openapi.json', express.static(`${__dirname}/openapi.json`));
    this.express.use(
      '/swagger',
      swaggerUi.serve,
      swaggerUi.setup(OpenApiDocument, { customSiteTitle: 'dAlumn Swagger' })
    );
    this.express.use(
      OpenApiValidator.middleware({
        apiSpec: OpenApiDocument as any,
        validateApiSpec: true,
        validateRequests: {
          removeAdditional: 'failing',
        },
      })
    );
  }

  private setupRoutes() {
    console.log('Setting up routes');
    this.express.use(this.root, new AuthController().routes);
    this.express.use(this.root, new GroupController().routes);
  }

  private setupErrorHandler() {
    console.log('Setting up error handling');

    this.express.use(errorMiddleware());
  }
}
