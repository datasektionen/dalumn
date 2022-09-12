import fs from 'fs';
import swaggerJSDoc from 'swagger-jsdoc';
import { definition } from './openapi/definition';

const options: swaggerJSDoc.OAS3Options = {
  apis: [
    `${__dirname}/../common/**/*-dto.ts`,
    `${__dirname}/resources/**/*.ts`,
    `${__dirname}/resources/**/openapi/*.yml`,
    `${__dirname}/openapi/**/*.yml`,
  ],
  definition,
};

const runtime = () => {
  try {
    const openApiSpec = swaggerJSDoc(options);
    fs.writeFileSync(`${__dirname}/openapi.json`, JSON.stringify(openApiSpec, null, 2));
  } catch (err) {
    console.log(`Error while generating OpenApi spec: ${err}`);
  }
};

runtime();
