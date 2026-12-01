import {
    FastifyRequest,
    FastifyReply,
    FastifyPluginCallback,
} from 'fastify';
import { ObserverClient } from '../client';

/**
 * Fastify plugin for Observer
 */
export const observerPlugin: FastifyPluginCallback<{
    client: ObserverClient;
}> = (fastify, options, done) => {
    const { client } = options;

    // Add onResponse hook
    fastify.addHook('onResponse', (request: FastifyRequest, reply: FastifyReply, done) => {
        // eslint-disable-next-line @typescript-eslint/no-explicit-any
        const latency = (reply as any).getResponseTime ? (reply as any).getResponseTime() : 0;

        // Get route pattern from Fastify
        // eslint-disable-next-line @typescript-eslint/no-explicit-any
        const route = (request as any).routerPath || request.url;

        const statusCode = reply.statusCode;

        // Track metrics (async, non-blocking)
        setImmediate(() => {
            client.track(request.method, route, statusCode, latency);
        });

        done();
    });

    done();
};
