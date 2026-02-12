import Fastify from 'fastify';
import cors from '@fastify/cors';
import config from './config.js';
import database from './services/database.js';
import queue from './services/queue.js';
import submissionRoutes from './routes/submissions.js';

const fastify = Fastify({
  logger: true,
  trustProxy: true,
  requestTimeout: 30000,
});

// Register CORS
await fastify.register(cors, {
  origin: true,
});

// Initialize database
await database.init();

// Register routes
await fastify.register(submissionRoutes);

// Graceful shutdown
const gracefulShutdown = async () => {
  console.log('Shutting down gracefully...');
  await fastify.close();
  await database.close();
  await queue.close();
  process.exit(0);
};

process.on('SIGTERM', gracefulShutdown);
process.on('SIGINT', gracefulShutdown);

// Start server
try {
  await fastify.listen({ port: config.port, host: config.host });
  console.log(`API Server listening on ${config.host}:${config.port}`);
} catch (err) {
  fastify.log.error(err);
  process.exit(1);
}
