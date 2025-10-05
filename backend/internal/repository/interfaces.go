package repository

import (
	"github.com/leelamahesh/A6/backend/internal/models"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	CreateUser(user *models.User) (*models.User, error)
	GetUserByID(id int) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	UpdateUser(id int, updates *models.UpdateUserRequest) (*models.User, error)
	DeleteUser(id int) error
	SetEmailVerified(id int, verified bool) error
	SetResetPasswordToken(email string, token string) error
	GetUserByResetToken(token string) (*models.User, error)
	ClearResetPasswordToken(id int) error
}

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
	CreateProduct(product *models.CreateProductRequest) (*models.Product, error)
	GetProductByID(id int) (*models.ProductWithCategory, error)
	GetProductBySKU(sku string) (*models.Product, error)
	GetProductBySlug(slug string) (*models.ProductWithCategory, error)
	UpdateProduct(id int, updates *models.UpdateProductRequest) (*models.Product, error)
	DeleteProduct(id int) error
	SearchProducts(params *models.ProductSearchParams) (*models.ProductListResponse, error)
	GetFeaturedProducts(limit int) ([]models.ProductWithCategory, error)
	UpdateStock(id int, quantity int) error
	GetLowStockProducts(threshold int) ([]models.Product, error)
}

// CategoryRepository defines the interface for category data operations
type CategoryRepository interface {
	CreateCategory(category *models.CreateCategoryRequest) (*models.Category, error)
	GetCategoryByID(id int) (*models.Category, error)
	GetCategoryByName(name string) (*models.Category, error)
	UpdateCategory(id int, updates *models.UpdateCategoryRequest) (*models.Category, error)
	DeleteCategory(id int) error
	GetAllCategories() ([]models.Category, error)
	GetCategoriesWithProductCount() ([]map[string]interface{}, error)
}

// OrderRepository defines the interface for order data operations
type OrderRepository interface {
	CreateOrder(order *models.CreateOrderRequest, userID int) (*models.OrderWithItems, error)
	GetOrderByID(id int) (*models.OrderWithItems, error)
	GetOrdersByUserID(userID int, page, limit int) ([]models.OrderWithItems, error)
	UpdateOrderStatus(id int, status string) error
	GetAllOrders(page, limit int) ([]models.OrderWithItems, error)
	GetOrdersByStatus(status string, page, limit int) ([]models.OrderWithItems, error)
	GetOrderStats(userID *int) (map[string]interface{}, error)
}

// CartRepository defines the interface for shopping cart data operations
type CartRepository interface {
	GetOrCreateCart(userID int) (*models.CartWithItems, error)
	AddToCart(userID, productID, quantity int) error
	UpdateCartItem(userID, productID, quantity int) error
	RemoveFromCart(userID, productID int) error
	ClearCart(userID int) error
	GetCartTotal(userID int) (float64, error)
	GetCartItemCount(userID int) (int, error)
}

// PaymentRepository defines the interface for payment data operations
type PaymentRepository interface {
	CreatePayment(payment *models.CreatePaymentRequest) (*models.Payment, error)
	GetPaymentByID(id int) (*models.Payment, error)
	GetPaymentsByOrderID(orderID int) ([]models.Payment, error)
	UpdatePaymentStatus(id int, status string) error
	GetPaymentsByUserID(userID int, page, limit int) ([]models.Payment, error)
	GetPaymentStats(userID *int) (map[string]interface{}, error)
	UpdatePaymentByRazorpayID(razorpayID string, updates map[string]interface{}) error
	GetPaymentByRazorpayID(razorpayID string) (*models.Payment, error)
	GetPaymentByStripeID(stripeID string) (*models.Payment, error)
}

// AddressRepository defines the interface for address data operations
type AddressRepository interface {
	CreateAddress(userID int, address *models.CreateAddressRequest) (*models.Address, error)
	GetAddressByID(id int) (*models.Address, error)
	GetAddressesByUserID(userID int) ([]models.Address, error)
	UpdateAddress(id int, updates *models.UpdateAddressRequest) (*models.Address, error)
	DeleteAddress(id int) error
	SetDefaultAddress(userID, addressID int) error
}

// ReviewRepository defines the interface for review data operations
type ReviewRepository interface {
	CreateReview(userID int, review *models.CreateReviewRequest) (*models.Review, error)
	GetReviewByID(id int) (*models.ReviewWithUser, error)
	GetReviewsByProductID(productID int, page, limit int) ([]models.ReviewWithUser, error)
	GetReviewsByUserID(userID int, page, limit int) ([]models.ReviewWithUser, error)
	UpdateReview(id int, updates *models.UpdateReviewRequest) (*models.Review, error)
	DeleteReview(id int) error
	GetProductReviewSummary(productID int) (*models.ProductReviewSummary, error)
	CanUserReviewProduct(userID, productID int) (bool, error)
}

// NotificationRepository defines the interface for notification data operations
type NotificationRepository interface {
	CreateNotification(notification *models.CreateNotificationRequest) (*models.Notification, error)
	GetNotificationByID(id int) (*models.Notification, error)
	GetNotificationsByUserID(userID int, page, limit int) ([]models.Notification, error)
	GetUnreadNotifications(userID int) ([]models.Notification, error)
	MarkAsRead(notificationID int) error
	MarkMultipleAsRead(notificationIDs []int) error
	DeleteNotification(id int) error
	GetNotificationStats(userID int) (*models.NotificationStats, error)
}

// CouponRepository defines the interface for coupon data operations
type CouponRepository interface {
	CreateCoupon(coupon *models.CreateCouponRequest) (*models.Coupon, error)
	GetCouponByID(id int) (*models.Coupon, error)
	GetCouponByCode(code string) (*models.Coupon, error)
	UpdateCoupon(id int, updates *models.UpdateCouponRequest) (*models.Coupon, error)
	DeleteCoupon(id int) error
	GetAllCoupons(page, limit int) ([]models.Coupon, error)
	ValidateCoupon(code string, orderTotal float64) (*models.CouponValidationResponse, error)
	GetActiveCoupons() ([]models.Coupon, error)
}

// AdminRepository defines the interface for admin-specific data operations
type AdminRepository interface {
	GetDashboardStats() (*models.AdminDashboardStats, error)
	GetSalesReport(days int) ([]models.SalesReport, error)
	GetTopSellingProducts(limit int) ([]models.TopSellingProduct, error)
	GetRecentOrders(limit int) ([]models.OrderWithItems, error)
	GetUserGrowthStats(days int) ([]map[string]interface{}, error)
	GetRevenueStats(days int) ([]map[string]interface{}, error)
	GetCategoryPerformance() ([]map[string]interface{}, error)
	GetInventoryAlerts() ([]models.Product, error)
	GetSystemHealth() (map[string]interface{}, error)
}