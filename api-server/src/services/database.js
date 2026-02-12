import pg from 'pg';
import config from '../config.js';

const { Pool } = pg;

class Database {
  constructor() {
    this.pool = new Pool(config.database);
    this.initialized = false;
  }

  async init() {
    if (this.initialized) return;
    
    const client = await this.pool.connect();
    try {
      await client.query(`
        CREATE TABLE IF NOT EXISTS submissions (
          id VARCHAR(21) PRIMARY KEY,
          language VARCHAR(20) NOT NULL,
          source_code TEXT NOT NULL,
          stdin TEXT,
          status VARCHAR(20) NOT NULL DEFAULT 'queued',
          stdout TEXT,
          stderr TEXT,
          compile_output TEXT,
          exit_code INTEGER,
          execution_time_ms INTEGER,
          memory_kb INTEGER,
          error_message TEXT,
          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
          updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );
        
        CREATE INDEX IF NOT EXISTS idx_submissions_status 
          ON submissions(status);
        
        CREATE INDEX IF NOT EXISTS idx_submissions_created 
          ON submissions(created_at DESC);
      `);
      
      this.initialized = true;
      console.log('Database initialized');
    } finally {
      client.release();
    }
  }

  async createSubmission(id, language, sourceCode, stdin) {
    const query = `
      INSERT INTO submissions (id, language, source_code, stdin, status)
      VALUES ($1, $2, $3, $4, 'queued')
      RETURNING id, status, created_at
    `;
    
    const result = await this.pool.query(query, [id, language, sourceCode, stdin]);
    return result.rows[0];
  }

  async getSubmission(id) {
    const query = `
      SELECT id, language, status, stdout, stderr, compile_output,
             exit_code, execution_time_ms, memory_kb, error_message,
             created_at, updated_at
      FROM submissions
      WHERE id = $1
    `;
    
    const result = await this.pool.query(query, [id]);
    return result.rows[0] || null;
  }

  async updateSubmissionResults(id, results) {
    const query = `
      UPDATE submissions
      SET status = $1, stdout = $2, stderr = $3, compile_output = $4,
          exit_code = $5, execution_time_ms = $6, memory_kb = $7,
          error_message = $8, updated_at = CURRENT_TIMESTAMP
      WHERE id = $9
    `;
    
    await this.pool.query(query, [
      results.status,
      results.stdout,
      results.stderr,
      results.compile_output,
      results.exit_code,
      results.execution_time_ms,
      results.memory_kb,
      results.error_message,
      id,
    ]);
  }

  async close() {
    await this.pool.end();
  }
}

export default new Database();
