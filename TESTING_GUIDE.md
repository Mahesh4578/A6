# A6 E-Commerce Application Testing Guide

This comprehensive testing guide provides manual testing procedures for both backend API endpoints and frontend UI workflows for the A6 e-commerce application.

## Server Configuration
- **Backend Server**: `http://127.0.0.1:8080`
- **Frontend Server**: `http://localhost:3000`

## Table of Contents
1. [Backend Server Stability Tests](#backend-server-stability-tests)
2. [User Registration/Login API Tests](#user-registrationlogin-api-tests)
3. [Product Browsing and Search API Tests](#product-browsing-and-search-api-tests)
4. [Complete E-Commerce API Tests](#complete-e-commerce-api-tests)
5. [Frontend UI Testing Instructions](#frontend-ui-testing-instructions)
6. [Troubleshooting](#troubleshooting)

---

## Backend Server Stability Tests

### 1. Basic Server Health Check
```bash
# Test if backend server is running
curl -X GET http://127.0.0.1:8080/admin/system/health \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

### 2. Server Response Time Test
```bash
# Test server response time
curl -w "@-" -o /dev/null -s http://127.0.0.1:8080/categories <<'EOF'
     time_namelookup:  %{time_namelookup}s\n
        time_connect:  %{time_connect}s\n
     time_appconnect:  %{time_appconnect}s\n
    time_pretransfer:  %{time_pretransfer}s\n
       time_redirect:  %{time_redirect}s\n
  time_starttransfer:  %{time_starttransfer}s\n
                     ----------\n
          time_total:  %{time_total}s\n
EOF
```

### 3. CORS Configuration Test
```bash
# Test CORS preflight
curl -X OPTIONS http://127.0.0.1:8080/products \
  -H "Origin: http://localhost:3000" \
  -H "Access-Control-Request-Method: GET" \
  -H "Access-Control-Request-Headers: Content-Type" \
  -v
```

---

## User Registration/Login API Tests

### 1. User Registration
```bash
# Register a new user
curl -X POST http://127.0.0.1:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "password": "SecurePass123!",
    "first_name": "Test",
    "last_name": "User",
    "phone": "1234567890"
  }'
```

**Expected Response:**
```json
{
  "message": "User registered successfully",
  "user_id": 1,
  "token": "jwt_token_here"
}
```

### 2. User Login
```bash
# Login with registered user
curl -X POST http://127.0.0.1:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testuser@example.com",
    "password": "SecurePass123!"
  }'
```

**Expected Response:**
```json
{
  "message": "Login successful",
  "token": "jwt_token_here",
  "user": {
    "id": 1,
    "email": "testuser@example.com",
    "first_name": "Test",
    "last_name": "User"
  }
}
```

### 3. Authentication Test
```bash
# Test protected endpoint with token
curl -X GET http://127.0.0.1:8080/cart \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## Product Browsing and Search API Tests

### 1. Get All Categories
```bash
# Fetch all product categories
curl -X GET http://127.0.0.1:8080/categories \
  -H "Content-Type: application/json"
```

### 2. Search Products
```bash
# Search for products
curl -X GET "http://127.0.0.1:8080/products/search?q=laptop&category=electronics&min_price=100&max_price=2000" \
  -H "Content-Type: application/json"
```

### 3. Get Featured Products
```bash
# Get featured products
curl -X GET http://127.0.0.1:8080/products/featured \
  -H "Content-Type: application/json"
```

### 4. Get Product by ID
```bash
# Get specific product details
curl -X GET http://127.0.0.1:8080/products/1 \
  -H "Content-Type: application/json"
```

### 5. Get Product by Slug
```bash
# Get product by slug
curl -X GET http://127.0.0.1:8080/products/slug/laptop-dell-xps13 \
  -H "Content-Type: application/json"
```

### 6. Search Categories
```bash
# Search categories
curl -X GET "http://127.0.0.1:8080/categories/search?q=electronics" \
  -H "Content-Type: application/json"
```

---

## Complete E-Commerce API Tests

### Cart Operations

#### 1. Add Item to Cart
```bash
curl -X POST http://127.0.0.1:8080/cart/items \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "product_id": 1,
    "quantity": 2
  }'
```

#### 2. Get Cart Contents
```bash
curl -X GET http://127.0.0.1:8080/cart \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### 3. Update Cart Item
```bash
curl -X PUT http://127.0.0.1:8080/cart/items/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "quantity": 3
  }'
```

#### 4. Get Cart Summary
```bash
curl -X GET http://127.0.0.1:8080/cart/summary \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### 5. Get Cart Item Count
```bash
curl -X GET http://127.0.0.1:8080/cart/count \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Order Operations

#### 1. Create Order from Cart
```bash
curl -X POST http://127.0.0.1:8080/orders/from-cart \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "shipping_address": {
      "street": "123 Main St",
      "city": "Anytown",
      "state": "CA",
      "zip": "12345",
      "country": "USA"
    },
    "billing_address": {
      "street": "123 Main St",
      "city": "Anytown",
      "state": "CA",
      "zip": "12345",
      "country": "USA"
    }
  }'
```

#### 2. Get User Orders
```bash
curl -X GET http://127.0.0.1:8080/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### 3. Get Order Details
```bash
curl -X GET http://127.0.0.1:8080/orders/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Payment Operations

#### 1. Get Payment Methods
```bash
curl -X GET http://127.0.0.1:8080/payments/methods \
  -H "Content-Type: application/json"
```

#### 2. Create Razorpay Order
```bash
curl -X POST http://127.0.0.1:8080/payments/razorpay/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "order_id": 1,
    "amount": 1999.99,
    "currency": "INR"
  }'
```

#### 3. Get User Payments
```bash
curl -X GET http://127.0.0.1:8080/payments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## Frontend UI Testing Instructions

### Prerequisites
1. Start the backend server: `cd backend && go run cmd/server/main.go`
2. Start the frontend server: `cd frontend && npm start`
3. Open browser and navigate to `http://localhost:3000`

### 1. Frontend Application Load Test

#### Steps:
1. **Open Browser**: Navigate to `http://localhost:3000`
2. **Verify Page Loads**: 
   - Check that the page loads without errors
   - Verify React app renders properly
   - Check browser console for any JavaScript errors
   - Verify CSS styles are applied correctly

#### Expected Results:
- ✅ Page loads within 3 seconds
- ✅ No console errors
- ✅ UI elements are properly styled
- ✅ Navigation menu is visible

### 2. User Registration Flow Test

#### Steps:
1. **Navigate to Registration**: Click on "Register" or "Sign Up" link
2. **Fill Registration Form**:
   - Email: `testuser@example.com`
   - Password: `SecurePass123!`
   - First Name: `Test`
   - Last Name: `User`
   - Phone: `1234567890`
3. **Submit Form**: Click "Register" button
4. **Verify Success**: Check for success message or redirect

#### Expected Results:
- ✅ Registration form is accessible
- ✅ All fields accept input correctly
- ✅ Form validation works (if implemented)
- ✅ Successful registration shows confirmation
- ✅ User is redirected to login or dashboard

### 3. User Login Flow Test

#### Steps:
1. **Navigate to Login**: Click on "Login" or "Sign In" link
2. **Enter Credentials**:
   - Email: `testuser@example.com`
   - Password: `SecurePass123!`
3. **Submit Form**: Click "Login" button
4. **Verify Success**: Check for successful login

#### Expected Results:
- ✅ Login form is accessible
- ✅ Credentials are accepted
- ✅ Successful login redirects to dashboard
- ✅ User authentication state is maintained
- ✅ Protected routes are accessible after login

### 4. Product Browsing Test

#### Steps:
1. **Access Product Catalog**: Navigate to products page
2. **Browse Categories**: Click on different category filters
3. **View Product Grid**: Verify products display correctly
4. **Product Details**: Click on a product to view details
5. **Product Images**: Verify images load correctly

#### Expected Results:
- ✅ Product catalog displays products
- ✅ Category filtering works
- ✅ Product cards show essential information
- ✅ Product detail page loads correctly
- ✅ Images render properly

### 5. Product Search Test

#### Steps:
1. **Find Search Box**: Locate search input field
2. **Enter Search Term**: Type "laptop" or other product keyword
3. **Submit Search**: Click search button or press Enter
4. **Review Results**: Check search results display
5. **Filter Results**: Use any available filters (price, category)

#### Expected Results:
- ✅ Search functionality is available
- ✅ Search returns relevant results
- ✅ Search results are properly displayed
- ✅ Filters work correctly
- ✅ "No results" message shows when appropriate

### 6. Shopping Cart Test

#### Steps:
1. **Add to Cart**: From product page, click "Add to Cart"
2. **View Cart**: Navigate to shopping cart
3. **Update Quantity**: Change item quantities
4. **Remove Items**: Remove items from cart
5. **Cart Persistence**: Refresh page and verify cart contents

#### Expected Results:
- ✅ Products can be added to cart
- ✅ Cart icon shows item count
- ✅ Cart displays correct items and prices
- ✅ Quantity updates work
- ✅ Item removal works
- ✅ Cart persists across page refreshes

### 7. Checkout Flow Test (if implemented)

#### Steps:
1. **Proceed to Checkout**: Click checkout from cart
2. **Shipping Information**: Fill shipping address
3. **Payment Method**: Select payment method
4. **Review Order**: Verify order details
5. **Place Order**: Complete the checkout process

#### Expected Results:
- ✅ Checkout process is accessible
- ✅ All forms accept input correctly
- ✅ Order summary is accurate
- ✅ Payment integration works (if implemented)
- ✅ Order confirmation is displayed

### 8. Responsive Design Test

#### Steps:
1. **Desktop View**: Test on full desktop browser
2. **Tablet View**: Resize browser to tablet dimensions (768px)
3. **Mobile View**: Resize browser to mobile dimensions (375px)
4. **Navigation**: Test navigation on different screen sizes
5. **Content Layout**: Verify content adapts properly

#### Expected Results:
- ✅ Layout adapts to different screen sizes
- ✅ Navigation works on mobile
- ✅ Text is readable on all devices
- ✅ Buttons and links are clickable
- ✅ Images scale appropriately

---

## Troubleshooting

### Common Backend Issues

1. **Server Not Starting**
   - Check if port 8080 is available: `netstat -an | grep 8080`
   - Verify database connection parameters
   - Check Go dependencies: `go mod tidy`

2. **Database Connection Issues**
   - Ensure PostgreSQL is running
   - Verify database credentials in environment variables
   - Check database exists: `createdb ecommerce_db`

3. **CORS Errors**
   - Verify CORS middleware is properly configured
   - Check frontend URL is allowed in CORS settings

### Common Frontend Issues

1. **Frontend Not Loading**
   - Check if port 3000 is available
   - Verify Node.js dependencies: `npm install`
   - Check for compilation errors in terminal

2. **API Connection Issues**
   - Verify backend server is running on port 8080
   - Check API endpoints in frontend code
   - Verify CORS configuration

3. **Authentication Issues**
   - Check JWT token storage (localStorage/sessionStorage)
   - Verify token is sent in Authorization header
   - Check token expiration

### Testing Tips

1. **Use Browser Developer Tools**
   - Network tab to monitor API calls
   - Console tab to check for JavaScript errors
   - Application tab to inspect localStorage/sessionStorage

2. **Test Different Scenarios**
   - Valid and invalid inputs
   - Empty states and error conditions
   - Network failures and timeouts

3. **Browser Compatibility**
   - Test on Chrome, Firefox, Safari
   - Test on different operating systems
   - Verify mobile responsiveness

### Performance Testing

1. **Load Time Metrics**
   - Initial page load: < 3 seconds
   - API response time: < 500ms
   - Image loading: < 2 seconds

2. **Memory Usage**
   - Monitor for memory leaks
   - Check performance tab in dev tools
   - Test with large datasets

---

## Test Results Template

Use this template to record your test results:

```
Date: ___________
Tester: ___________

Backend Server Tests:
[ ] Server Health Check - PASS/FAIL
[ ] Response Time Test - PASS/FAIL (____ms)
[ ] CORS Configuration - PASS/FAIL

Authentication Tests:
[ ] User Registration - PASS/FAIL
[ ] User Login - PASS/FAIL
[ ] Token Authentication - PASS/FAIL

Product API Tests:
[ ] Get Categories - PASS/FAIL
[ ] Product Search - PASS/FAIL
[ ] Featured Products - PASS/FAIL

Cart API Tests:
[ ] Add to Cart - PASS/FAIL
[ ] Get Cart - PASS/FAIL
[ ] Update Cart - PASS/FAIL

Frontend UI Tests:
[ ] Application Load - PASS/FAIL
[ ] User Registration UI - PASS/FAIL
[ ] User Login UI - PASS/FAIL
[ ] Product Browsing UI - PASS/FAIL
[ ] Product Search UI - PASS/FAIL
[ ] Shopping Cart UI - PASS/FAIL

Notes:
_________________________________
_________________________________
_________________________________
```

This comprehensive testing guide covers all aspects of your A6 e-commerce application testing requirements. Use the curl commands for backend API testing and follow the step-by-step UI instructions for frontend testing.