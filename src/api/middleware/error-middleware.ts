import { NextFunction, Request, Response } from 'express';

export const errorMiddleware = () => {
  return (error: Error, _req: Request, res: Response, next: NextFunction) => {
    switch (error.name) {
      // TODO

      case 'TokenError': // passport
      case 'Bad Request': // express-open-api-validator
      case 'BadRequestError':
        return res.status(400).json({ error: error.message });

      case 'Unauthorized': // express-open-api-validator
        return res.status(401).json({ error: 'Unauthorized' });
      case 'UnauthorizedError':
        return res.status(401).json({ error: error.message });

      case 'ForbiddenError':
        return res.status(403).json({ error: error.message });

      case 'Not Found': // express-open-api-validator
        return res.status(404).json({ error: 'Not Found' });
      case 'NotFoundError':
        return res.status(404).json({ error: error.message });

      case 'Conflict':
      case 'ConflictError':
        return res.status(409).json({ error: error.message });

      case 'NotImplementedError':
        return res.status(501).json({ error: error.message });

      default:
        console.error(`Unmapped error ${error.name} occurred: ${error.message}`);
        return res.status(500).json({ error: 'Internal Server Error' });
    }
  };
};
