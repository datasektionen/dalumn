import swaggerJSDoc from 'swagger-jsdoc';
import { COOKIE_NAME } from '../constants';

export const definition: swaggerJSDoc.OAS3Definition = {
  openapi: '3.0.0',
  info: {
    title: 'dAlumn',
    version: '1.0.0',
    license: {
      name: 'Swagger spec',
      url: 'openapi.json',
    },
  },
  servers: [
    {
      url: 'http://localhost:3000',
      description: 'Development server',
    },
    {
      url: 'https://api.dalumn.se',
      description: 'dAlumn server',
    },
  ],
  components: {
    securitySchemes: {
      cookieAuth: {
        type: 'apiKey',
        in: 'cookie',
        name: COOKIE_NAME,
      },
      ApiKeyAuth: {
        type: 'apiKey',
        in: 'header',
        name: 'X-API-Key',
      },
    },
  },
};
