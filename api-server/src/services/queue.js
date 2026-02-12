import Redis from 'ioredis';
import config from '../config.js';

class QueueService {
  constructor() {
    this.client = new Redis(config.redis);
    
    this.client.on('error', (err) => {
      console.error('Redis connection error:', err);
    });
  }

  async enqueue(submissionId, language, sourceCode, stdin) {
    const job = {
      submission_id: submissionId,
      language,
      source_code: sourceCode,
      stdin: stdin || '',
      queued_at: Date.now(),
    };
    
    const jobData = JSON.stringify(job);
    await this.client.lpush(config.submission.queueName, jobData);
    
    console.log(`Job enqueued: ${submissionId}`);
  }

  async close() {
    await this.client.quit();
  }
}

export default new QueueService();
