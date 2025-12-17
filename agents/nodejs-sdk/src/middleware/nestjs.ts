import {
    Injectable,
    NestInterceptor,
    ExecutionContext,
    CallHandler,
} from '@nestjs/common';
import { Observable } from 'rxjs';
import { tap } from 'rxjs/operators';
import { ObserverClient } from '../client';

/**
 * NestJS interceptor for Observer
 */
@Injectable()
export class ObserverInterceptor implements NestInterceptor {
    constructor(private readonly client: ObserverClient) { }

    intercept(context: ExecutionContext, next: CallHandler): Observable<any> {
        const startTime = Date.now();
        const request = context.switchToHttp().getRequest();
        const response = context.switchToHttp().getResponse();

        return next.handle().pipe(
            tap(() => {
                const latency = Date.now() - startTime;

                // Get route pattern from NestJS
                const route = request.route?.path || request.url;

                // Track metrics (async, non-blocking)
                setImmediate(() => {
                    this.client.track(
                        request.method,
                        route,
                        response.statusCode,
                        latency
                    );
                });
            })
        );
    }
}
