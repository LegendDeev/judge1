import config from '../config.js';

export function validateSubmission(request, reply, done) {
  const { language, source_code, stdin } = request.body;

  if (!language || typeof language !== 'string') {
    return reply.code(400).send({ error: 'Invalid or missing language' });
  }

  if (!config.submission.supportedLanguages.includes(language)) {
    return reply.code(400).send({
      error: `Unsupported language. Supported: ${config.submission.supportedLanguages.join(', ')}`,
    });
  }

  if (!source_code || typeof source_code !== 'string') {
    return reply.code(400).send({ error: 'Invalid or missing source_code' });
  }

  if (source_code.length > config.submission.maxSourceCodeSize) {
    return reply.code(400).send({
      error: `Source code exceeds maximum size of ${config.submission.maxSourceCodeSize} bytes`,
    });
  }

  if (stdin !== undefined && stdin !== null) {
    if (typeof stdin !== 'string') {
      return reply.code(400).send({ error: 'stdin must be a string' });
    }
    
    if (stdin.length > config.submission.maxStdinSize) {
      return reply.code(400).send({
        error: `stdin exceeds maximum size of ${config.submission.maxStdinSize} bytes`,
      });
    }
  }

  done();
}
