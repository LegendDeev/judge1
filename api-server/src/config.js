export default {
  port: parseInt(process.env.API_PORT || '3000', 10),
  host: process.env.API_HOST || '0.0.0.0',
  
  database: {
    host: process.env.DB_HOST || 'postgres',
    port: parseInt(process.env.DB_PORT || '5432', 10),
    database: process.env.DB_NAME || 'codeexec',
    user: process.env.DB_USER || 'codeexec',
    password: process.env.DB_PASSWORD || 'changeme',
    max: 20,
    idleTimeoutMillis: 30000,
    connectionTimeoutMillis: 10000,
  },
  
  redis: {
    host: process.env.REDIS_HOST || 'redis',
    port: parseInt(process.env.REDIS_PORT || '6379', 10),
    maxRetriesPerRequest: 3,
  },
  
  submission: {
    maxSourceCodeSize: 65536, // 64KB
    maxStdinSize: 10240,      // 10KB
    queueName: 'code_execution_queue',
    supportedLanguages: ["cpp", "c", "java", "rust",
    "python", "python2", "javascript", "typescript",
    "ruby", "php", "perl", "bash", "r",
    "swift", "kotlin", "csharp"],
  },
};
