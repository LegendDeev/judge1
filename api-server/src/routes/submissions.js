import { nanoid } from 'nanoid';
import { validateSubmission } from '../middleware/validation.js';
import database from '../services/database.js';
import queue from '../services/queue.js';

export default async function submissionRoutes(fastify) {
  // Submit code for execution
  fastify.post('/submissions', {
    preHandler: validateSubmission,
  }, async (request, reply) => {
    const { language, source_code, stdin } = request.body;
    
    const submissionId = nanoid();
    
    try {
      await database.createSubmission(submissionId, language, source_code, stdin);
      await queue.enqueue(submissionId, language, source_code, stdin);
      
      return reply.code(201).send({
        id: submissionId,
        status: 'queued',
      });
    } catch (error) {
      console.error('Submission error:', error);
      return reply.code(500).send({ error: 'Failed to create submission' });
    }
  });

  // Get submission result
  fastify.get('/submissions/:id', async (request, reply) => {
    const { id } = request.params;
    
    try {
      const submission = await database.getSubmission(id);
      
      if (!submission) {
        return reply.code(404).send({ error: 'Submission not found' });
      }
      
      return reply.send(submission);
    } catch (error) {
      console.error('Fetch error:', error);
      return reply.code(500).send({ error: 'Failed to fetch submission' });
    }
  });

  // Health check
  fastify.get('/health', async () => {
    return { status: 'ok', timestamp: Date.now() };
  });
}
