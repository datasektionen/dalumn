import { COOKIE_NAME } from '@/api/constants';
import { endpoint, getContext, okResponse } from '@/api/utils';
import { BadRequestError } from '@/common';
import { CreateUserService, GetUserService } from '@/service';
import { getEnvVariable } from '@/utils';
import { Request, Response, Router } from 'express';
import { PassportStatic } from 'passport';
import { Strategy as GoogleStrategy, VerifyCallback } from 'passport-google-oauth2';

export class AuthController {
  private passport: PassportStatic;

  constructor(passport: PassportStatic) {
    this.passport = passport;
    this.setupPassport();
  }

  private setupPassport() {
    this.passport.use(
      new GoogleStrategy(
        {
          clientID: getEnvVariable('GOOGLE_CLIENT_ID'),
          clientSecret: getEnvVariable('GOOGLE_CLIENT_SECRET'),
          callbackURL: getEnvVariable('GOOGLE_REDIRECT_URI'),
          passReqToCallback: true,
        },
        async (_: Request, __: string, ___: string, profile: any, done: VerifyCallback) => {
          try {
            const service = new CreateUserService(getContext());
            const user = await service.findOrCreate(profile.id, {
              email: profile.email,
              googleId: profile.id,
              image: profile.picture,
              name: profile.displayName,
              // verified and banned is automatically set to false by prisma
              roleId: null,
            });
            return done(null, { ...user, permissions: user.Role?.permissions ?? [] });
          } catch (err) {
            return done(err, null);
          }
        }
      )
    );

    this.passport.serializeUser((user: any, done) => {
      return done(null, user.id);
    });

    this.passport.deserializeUser(async (id: string, done) => {
      const service = new GetUserService(getContext());
      try {
        const user = await service.findById(id);
        return done(null, { ...user, permissions: user?.Role?.permissions ?? [] });
      } catch (err) {
        return done(err, null);
      }
    });
  }

  public get routes(): Router {
    const router = Router();

    /**
     * @openapi
     * /auth/login/{provider}:
     *  get:
     *    summary: Start a login request
     *    security: []
     *    parameters:
     *      - *providerParam
     *    responses:
     *      301:
     *        description: Redirection to OAuth2 service.
     *    tags:
     *      - Auth
     */
    // TODO: Redirect to success if already logged in, use a middleware
    router.get('/auth/login/google', this.passport.authenticate('google', { scope: ['email', 'profile'] }));
    router.get('/auth/login/:provider', endpoint(this.login)); // Used to return a Bad Request

    /**
     * @openapi
     * /auth/callback/{provider}:
     *  get:
     *    summary: Callback URL for OAuth2 code flow
     *    operationId: authCallback
     *    security: []
     *    x-allow-unknown-query-parameters: true
     *    parameters:
     *      - *providerParam
     *    responses:
     *      200:
     *        description: Authentication success.
     *    tags:
     *      - Auth
     */
    router.get('/auth/callback/google', this.callbackGoogle());
    router.get('/auth/callback/:provider', endpoint(this.callback)); // Used to return Bad Request

    /**
     * @openapi
     * /auth/success/{provider}:
     *  get:
     *    summary: Authorization succeeded.
     *    operationId: authSuccess
     *    security: []
     *    x-allow-unknown-query-parameters: true
     *    parameters:
     *      - *providerParam
     *    responses:
     *      200:
     *        description: Authentication success.
     *    tags:
     *      - Auth
     */
    router.get('/auth/success/:provider', endpoint(this.success));

    /**
     * @openapi
     * /auth/logout:
     *  get:
     *    summary: Logout
     *    operationId: authLogout
     *    security: []
     *    responses:
     *      200:
     *        description: Logout success.
     *        headers:
     *          Set-Cookie:
     *            schema:
     *              type: string
     *              example: dalumn.sessionid=; Path=/; Expires=Thu, 01 Jan 1970 00:00:00 GMT
     *    tags:
     *      - Auth
     */
    router.get('/auth/logout', endpoint(this.logout));

    return router;
  }

  private login = async (req: Request, res: Response) => {
    throw new BadRequestError('Invalid login provider.');
  };

  private callback = async (req: Request, res: Response) => {
    throw new BadRequestError('Invalid login callback.');
  };

  private callbackGoogle = () => [
    this.passport.authenticate('google', {
      failureRedirect: '/auth/login/google',
      successRedirect: '/auth/success/google',
      failureMessage: true,
    }),
  ];

  private success = async (req: Request, res: Response) => {
    // TODO: redirect to client?
    return okResponse(res);
  };

  private logout = async (req: Request, res: Response) => {
    res.clearCookie(COOKIE_NAME);
    req.session.destroy(() => {
      okResponse(res);
    });
  };
}
