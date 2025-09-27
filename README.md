# MongoGin 🚀  

API project built with **Go (Gin framework)** and **MongoDB**, fully containerized using **Docker**.  

This setup provides:  

- **Go API container** – Your application  
- **MongoDB container** – With persistent storage  
- **Mongo Express** – Web-based database management  
- **Pre-loaded sample data** – For testing 

## 📦 What You Get

1. **MongoDB Container** - Isolated database instance
2. **Go API Container** - Your application
3. **Mongo Express** - Web-based MongoDB admin interface
4. **Sample Data** - Pre-loaded test data
5. **Persistent Storage** - Data survives container restarts

## 🚀 Quick Start

### Step 1: Install Docker

- **Windows/Mac**: Download Docker Desktop
- **Linux**: `sudo apt-get install docker docker-compose`

### Step 2: Create Files

Create these files in your project root:

1. `Dockerfile` (for your Go app)
2. `docker-compose.yml` (orchestrates all services)
3. `init-mongo.js` (initializes database with sample data)
4. Update `controller/controller.go` (supports both local and Docker)

### Step 3: Run Everything

```bash
# Build and start all services
docker-compose up --build

# Or run in background
docker-compose up -d --build
```

## 🔗 Access Points

Once running, you can access:

- **Your API**: <http://localhost:8080>
- **MongoDB Admin**: <http://localhost:8081> (admin/admin123)
- **MongoDB Direct**: localhost:27017

## 🧪 Test Your Setup

### Health Check

```bash
curl http://localhost:8080/
```

### Get Sample Movies

```bash
curl http://localhost:8080/api/movies
```

### Add New Movie

```bash
curl -X POST http://localhost:8080/api/movie \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "docker-001",
    "movie": "Squid Game", 
    "watched": false
  }'
```

## 🛠 Development Commands

```bash
# View logs
docker-compose logs api
docker-compose logs mongodb

# Stop services
docker-compose down

# Stop and remove volumes (deletes data)
docker-compose down -v

# Rebuild after code changes
docker-compose up --build

# Access MongoDB shell
docker exec -it netflix_mongodb mongosh -u rohanchourasia -p Rohan123

# Access container bash
docker exec -it netflix_api sh
```

## 📁 Project Structure

```
mongogin/
├── Dockerfile
├── docker-compose.yml
├── init-mongo.js
├── main.go
├── go.mod
├── router/
│   └── router.go
├── controller/
│   ├── controller.go (updated)
│   └── controller_test.go
└── model/
    └── models.go
```

## 🔧 Configuration

### Environment Variables

- `MONGO_URI`: Connection string (set automatically in Docker)
- Local dev: `mongodb://localhost:27017/netflix`
- Docker: `mongodb://rohanchourasia:Rohan123@mongodb:27017/netflix?authSource=admin`

### Credentials

- **MongoDB**: rohanchourasia / Rohan123
- **Mongo Express**: admin / admin123

## 🐛 Troubleshooting

### Port Already in Use

```bash
# Check what's using port
sudo lsof -i :8080
sudo lsof -i :27017

# Kill process
sudo kill -9 <PID>
```

### Container Won't Start

```bash
# Check logs
docker-compose logs

# Restart specific service
docker-compose restart mongodb
```

### Data Not Persisting

- Data is stored in Docker volume `mongodb_data`
- Use `docker-compose down -v` to reset data

## ✅ Benefits of This Setup

1. **Consistent Environment** - Same setup across all machines
2. **No MongoDB Installation** - Everything in containers
3. **Easy Cleanup** - Remove containers when done
4. **Scalable** - Easy to add more services
5. **Development Friendly** - Hot reload supported

## 🎯 Next Steps

1. Create all the Docker files I provided
2. Run `docker-compose up --build`
3. Test the API endpoints
4. Use Mongo Express to view data visually
5. Develop your features!

This setup eliminates all MongoDB connection issues and gives you a professional development environment! 🚀
