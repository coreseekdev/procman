web: npm start # port:3000, env:NODE_ENV=production
worker: node worker.js # env:NODE_ENV=worker
db: postgres -D /usr/local/var/postgres
redis: redis-server --port 6379
scheduler: python scheduler.py # depends:web,db