# E-commerce Application Setup Instructions

## Project Overview
A complete full-stack e-commerce clothing website with Go backend (using only standard library) and React frontend.

## Tech Stack
- **Backend**: Go (standard library only - net/http, encoding/json, database/sql)
- **Frontend**: React.js with modern hooks and context API
- **Database**: PostgreSQL
- **Payment**: Razorpay (primary), Stripe (secondary)
- **Styling**: Custom CSS with responsive design

## Prerequisites
1. Go 1.19+ installed
2. Node.js 16+ and npm
3. PostgreSQL 12+ running
4. Git

## Backend Setup

### 1. Database Setup
```bash
# Create PostgreSQL database
createdb ecommerce_db

# Create user (optional)
psql -c "CREATE USER ecommerce_user WITH PASSWORD 'ecommerce_password';"
psql -c "GRANT ALL PRIVILEGES ON DATABASE ecommerce_db TO ecommerce_user;"
```

### 2. Environment Variables
Create `.env` file in backend root:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=ecommerce_user
DB_PASSWORD=ecommerce_password
DB_NAME=ecommerce_db
RAZORPAY_KEY=your_razorpay_key
RAZORPAY_SECRET=your_razorpay_secret
STRIPE_SECRET_KEY=your_stripe_secret_key
JWT_SECRET=your_jwt_secret_key_here
```

### 3. Backend Installation
```bash
cd backend
go mod tidy
go mod download

# Test database connection and run migrations
go run test_db.go

# Start the server
go run cmd/server/main.go
```

Server will start at: http://localhost:8080

## Frontend Setup

### 1. Frontend Installation
```bash
cd frontend
npm install
```

### 2. Start Frontend
```bash
npm start
```

Frontend will start at: http://localhost:3000

## API Endpoints

### Authentication
- `POST /register` - User registration
- `POST /login` - User login

### Products (Public)
- `GET /products/search` - Search products with filters
- `GET /products/featured` - Get featured products
- `GET /products/{id}` - Get product by ID
- `GET /categories` - Get all categories

### Admin (Protected)
- `GET /admin/dashboard/stats` - Dashboard statistics
- `POST /admin/products` - Create product
- `PUT /admin/products/{id}` - Update product
- `DELETE /admin/products/{id}` - Delete product
- `POST /admin/categories` - Create category

### Cart (Protected)
- `GET /cart` - Get user cart
- `POST /cart/items` - Add item to cart
- `PUT /cart/items/{id}` - Update cart item
- `DELETE /cart/items/{id}` - Remove cart item

### Orders (Protected)
- `POST /orders` - Create order
- `GET /orders/{id}` - Get order details
- `GET /orders/user` - Get user orders

### Payments (Protected)
- `POST /payments` - Process payment
- `GET /payments/{id}` - Get payment details

## Features Implemented

### Customer Features
- ✅ User registration and authentication
- ✅ Product catalog with search and filtering
- ✅ Shopping cart functionality
- ✅ Checkout process with payment integration
- ✅ Order history and tracking
- ✅ Responsive design for mobile/tablet

### Admin Features
- ✅ Admin dashboard with analytics
- ✅ Product management (CRUD operations)
- ✅ Category management
- ✅ Order management
- ✅ Inventory tracking with low stock alerts
- ✅ Real-time statistics

### Technical Features
- ✅ JWT-based authentication
- ✅ Role-based access control
- ✅ Standard library HTTP routing
- ✅ Custom middleware (CORS, logging, auth)
- ✅ Database migrations
- ✅ Error handling and validation
- ✅ Responsive CSS design

## Default Admin Account
To create an admin account, you'll need to manually update the database:
```sql
UPDATE users SET role = 'admin' WHERE email = 'your-email@example.com';
```

## Development Workflow

1. **Start Backend**: `cd backend && go run cmd/server/main.go`
2. **Start Frontend**: `cd frontend && npm start`
3. **Access Application**: http://localhost:3000
4. **Access Admin**: Login and go to /dashboard (admin role required)

## Production Deployment

### Backend Deployment
1. Build: `go build -o main cmd/server/main.go`
2. Set environment variables
3. Run: `./main`

### Frontend Deployment
1. Build: `npm run build`
2. Serve static files from `build/` directory

## Troubleshooting

### Database Connection Issues
- Ensure PostgreSQL is running
- Check database credentials in .env
- Verify database exists: `psql -l`

### CORS Issues
- Backend CORS middleware is configured for http://localhost:3000
- Update CORS settings for production domain

### Payment Integration
- Add real Razorpay/Stripe credentials in .env
- Test with sandbox/test keys first

## Project Structure
```
A6/
├── backend/
│   ├── cmd/server/main.go          # Main server entry point
│   ├── internal/
│   │   ├── handlers/              # HTTP handlers
│   │   ├── middleware/            # Custom middleware
│   │   ├── models/                # Data models
│   │   ├── repository/            # Database layer
│   │   ├── services/              # Business logic
│   │   ├── router/                # Custom HTTP router
│   │   └── utils/                 # Utilities (JWT, password, etc.)
│   ├── migrations/                # Database migrations
│   └── go.mod                     # Go dependencies
├── frontend/
│   ├── src/
│   │   ├── components/            # React components
│   │   ├── App.js                 # Main app component
│   │   └── *.css                  # Component styles
│   ├── public/                    # Static assets
│   └── package.json               # Node dependencies
└── README.md                      # This file
```

## Next Steps
1. Add real payment gateway credentials
2. Implement email notifications
3. Add image upload functionality
4. Set up monitoring and logging
5. Deploy to production environment

## Support
For issues or questions, refer to the code comments and documentation within each component.