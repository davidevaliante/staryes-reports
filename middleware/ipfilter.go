package middleware

import (
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Allowed IPs whitelist
var allowedIPs = map[string]bool{
	"142.93.110.215": true,
	"95.217.229.246": true,
	"3.123.202.248":  true,
}

// IPWhitelist middleware blocks all requests from IPs not in the whitelist
func IPWhitelist() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := getClientIP(c)

		// Log for debugging
		log.Printf("IP Check - ClientIP: %s, RemoteAddr: %s, X-Forwarded-For: %s, X-Real-IP: %s, Gin-ClientIP: %s",
			clientIP,
			c.Request.RemoteAddr,
			c.GetHeader("X-Forwarded-For"),
			c.GetHeader("X-Real-IP"),
			c.ClientIP())

		if !allowedIPs[clientIP] {
			log.Printf("Access denied for IP: %s", clientIP)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Access denied: IP not allowed",
				"ip":    clientIP,
			})
			return
		}

		c.Next()
	}
}

// getClientIP extracts the real client IP from the request
func getClientIP(c *gin.Context) string {
	// Check X-Forwarded-For header first (for proxied requests)
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, the first one is the client
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			clientIP := strings.TrimSpace(ips[0])
			if ip := net.ParseIP(clientIP); ip != nil {
				return clientIP
			}
		}
	}

	// Check X-Real-IP header
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		if ip := net.ParseIP(xri); ip != nil {
			return xri
		}
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}
	return ip
}
