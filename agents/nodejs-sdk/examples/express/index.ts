import express from 'express';
import { ObserverClient, observerMiddleware } from '@observer/nodejs-sdk';

// Create Observer client
const observer = new ObserverClient({
    ingestUrl: 'http://localhost:8080',
    apiKey: 'dev_api_key_insecure_change_in_production',
    serviceName: 'express-example',
    environment: 'development',
    onError: (error) => {
        console.error('Observer error:', error);
    },
});

// Create Express app
const app = express();

// Add Observer middleware
app.use(observerMiddleware(observer));

// Define routes
app.get('/', (req, res) => {
    res.json({ message: 'Hello from Express with Observer!' });
});

app.get('/users/:id', (req, res) => {
    res.json({ userId: req.params.id });
});

app.get('/error', (req, res) => {
    res.status(500).json({ error: 'Something went wrong' });
});

app.post('/users', (req, res) => {
    res.status(201).json({ message: 'User created' });
});

// Start server
const PORT = 3000;
app.listen(PORT, () => {
    console.log(`Express server listening on port ${PORT}`);
    console.log(`Try: http://localhost:${PORT}`);
    console.log(`Try: http://localhost:${PORT}/users/123`);
});

// Graceful shutdown
process.on('SIGTERM', async () => {
    console.log('SIGTERM received, closing observer...');
    await observer.close();
    process.exit(0);
});
