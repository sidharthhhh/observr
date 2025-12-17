import Fastify from 'fastify';
import { ObserverClient, observerPlugin } from '@observer/nodejs-sdk';

// Create Observer client
const observer = new ObserverClient({
    ingestUrl: 'http://localhost:8080',
    apiKey: 'dev_api_key_insecure_change_in_production',
    serviceName: 'fastify-example',
    environment: 'development',
});

// Create Fastify instance
const fastify = Fastify({
    logger: true,
});

// Register Observer plugin
fastify.register(observerPlugin, { client: observer });

// Define routes
fastify.get('/', async (request, reply) => {
    return { message: 'Hello from Fastify with Observer!' };
});

fastify.get('/users/:id', async (request, reply) => {
    const { id } = request.params as { id: string };
    return { userId: id };
});

fastify.get('/error', async (request, reply) => {
    reply.code(500);
    return { error: 'Something went wrong' };
});

fastify.post('/users', async (request, reply) => {
    reply.code(201);
    return { message: 'User created' };
});

// Start server
const start = async () => {
    try {
        await fastify.listen({ port: 3001 });
        console.log('Fastify server listening on port 3001');
        console.log('Try: http://localhost:3001');
        console.log('Try: http://localhost:3001/users/123');
    } catch (err) {
        fastify.log.error(err);
        process.exit(1);
    }
};

start();

// Graceful shutdown
process.on('SIGTERM', async () => {
    console.log('SIGTERM received, closing observer...');
    await observer.close();
    await fastify.close();
    process.exit(0);
});
