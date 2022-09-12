import swaggerJSDoc from 'swagger-jsdoc';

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
      description: 'Etimo server',
    },
  ],
  components: {
    securitySchemes: {
      jwtCookie: {
        type: 'apiKey',
        in: 'cookie',
        name: 'ea-jwt',
      },
      refreshTokenCookie: {
        type: 'apiKey',
        in: 'cookie',
        name: 'ea-rt',
      },
      ApiKeyParameter: {
        type: 'apiKey',
        in: 'query',
        name: 'apiKey',
      },
    },
  },
};
