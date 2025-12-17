import { Request, Response, NextFunction } from 'express';
import { ObserverClient } from '../client';

/**
 * Express middleware for Observer
 */
export function observerMiddleware(client: ObserverClient) {
    return (req: Request, res: Response, next: NextFunction) => {
        const startTime = Date.now();

        // Capture response finish event
        res.on('finish', () => {
            const latency = Date.now() - startTime;

            // Get route pattern from Express
            const route = req.route?.path || req.path;

            // Track metrics (async, non-blocking)
            setImmediate(() => {
                client.track(req.method, route, res.statusCode, latency);
            });
        });

        next();
    };
}
