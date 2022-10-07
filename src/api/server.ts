import { uuid } from '@/common';
import { getEnvVariable, isDevelopment, isProduction } from '@/utils';
import connectPgSimple, { PGStore } from 'connect-pg-simple';
import cors from 'cors';
import express, { Application } from 'express';
import * as OpenApiValidator from 'express-openapi-validator';
import session from 'express-session';
import { Server } from 'http';
import passport from 'passport';
import swaggerUi from 'swagger-ui-express';
import { COOKIE_MAX_AGE_MS, COOKIE_NAME } from './constants';
import { contextMiddleware, setContextMiddleware } from './middleware/context-middlware';
import { errorMiddleware } from './middleware/error-middleware';
import OpenApiDocument from './openapi.json';
import { AuthController, GroupController, RoleController, UserController } from './resources';

export class DalumnServer {
  private port: number;
  private express: Application;
  private server?: Server;
  private ready?: boolean;
  private root: string;
  private pgSession: typeof PGStore;

  constructor(port?: number) {
    this.port = port ?? 3000;
    this.root = getEnvVariable('API_ROOT', '/');
    this.express = express();
    this.pgSession = connectPgSimple(session);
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
        validateSecurity: false, // We validate security ourselves
        validateApiSpec: true, // TODO: Use patched package that doesn't print errors
        validateRequests: {
          removeAdditional: 'failing',
        },
      })
    );

    this.configSessions();
  }

  private configSessions() {
    this.express.use(
      session({
        secret: getEnvVariable('SESSION_SECRET'),
        cookie: {
          secure: isProduction(),
          httpOnly: false,
          sameSite: 'strict',
          domain: isProduction() ? 'dalumn.se' : 'localhost',
          maxAge: COOKIE_MAX_AGE_MS,
        },
        genid: uuid,
        name: COOKIE_NAME,
        resave: true,
        saveUninitialized: false,
        rolling: true,
        store: new this.pgSession({
          createTableIfMissing: true,
          tableName: 'sessions',
          conString: getEnvVariable('DATABASE_URL'),
          errorLog: (message: string) => console.log(message),
        }),
      })
    );

    this.express.use(passport.initialize());
    this.express.use(passport.session());
    // Additional passport config in auth-controller.ts
  }

  private setupRoutes() {
    console.log('Setting up routes');
    this.express.use(this.root, new AuthController(passport).routes);
    this.express.use(this.root, new GroupController().routes);
    this.express.use(this.root, new UserController().routes);
    this.express.use(this.root, new RoleController().routes);
  }

  private setupErrorHandler() {
    console.log('Setting up error handling');

    this.express.use(errorMiddleware());
  }
}
