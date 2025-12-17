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
        const latency = reply.getResponseTime();

        // Get route pattern from Fastify
        const route = request.routerPath || request.url;

        // Track metrics (async, non-blocking)
        setImmediate(() => {
            client.track(request.method, route, reply.statusCode, latency);
        });

        done();
    });

    done();
};
