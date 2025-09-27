// MongoDB initialization script
// This runs when MongoDB container starts for the first time

// Switch to netflix database
db = db.getSiblingDB('netflix');

// Create user for the netflix database
db.createUser({
  user: 'rohanchourasia',
  pwd: 'Rohan123',
  roles: [
    {
      role: 'readWrite',
      db: 'netflix'
    }
  ]
});

// Create watchlist collection with some sample data
db.createCollection('watchlist');

// Insert sample data
db.watchlist.insertMany([
  {
    customer_id: "sample-001",
    movie: "Stranger Things",
    watched: false
  },
  {
    customer_id: "sample-002", 
    movie: "The Crown",
    watched: true
  },
  {
    customer_id: "sample-003",
    movie: "Money Heist",
    watched: false
  }
]);

print("Database and sample data created successfully!");