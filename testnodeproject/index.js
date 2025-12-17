const express = require('express');
const { ObserverClient, observerMiddleware } = require('./local-sdk');

// Initialize the Observr SDK
// This client will collect metrics and send them to the Ingestion Service
const observer = new ObserverClient({
    ingestUrl: 'http://localhost:8080', // URL of the Ingestion Service
    apiKey: 'dev_api_key_insecure_change_in_production', // Default dev key
    serviceName: 'test-node-service',
    environment: 'development',
});

const app = express();
const PORT = 3001; // Using 3001 to avoid conflict if something is on 3000

// Add the Observer middleware
// This will automatically track:
// - Request duration (latency)
// - Status codes
// - HTTP methods and routes
//And send them to the ingestion service asynchronously
app.use(observerMiddleware(observer));

// Health check API as requested
app.get('/health', (req, res) => {
    res.json({ status: 'ok', timestamp: new Date() });
});

// A test endpoint to generate some random latency
app.get('/api/data', (req, res) => {
    const delay = Math.floor(Math.random() * 200);
    setTimeout(() => {
        res.json({ data: 'Sample data', delay_ms: delay });
    }, delay);
});

// Start the server
app.listen(PORT, async () => {
    console.log(`Test server running on port ${PORT}`);
    console.log(`Health check available at http://localhost:${PORT}/health`);

    // Generate load
    console.log("Generating load...");
    for (let i = 0; i < 2000; i++) {
        observer.track('GET', '/api/load', 200, Math.random() * 100);
        if (i % 100 === 0) await new Promise(r => setTimeout(r, 10));
    }
    console.log("Load generation sent.");
});
