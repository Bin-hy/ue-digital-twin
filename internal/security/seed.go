package security

import (
    "github.com/casbin/casbin/v2"
)

func Seed(e *casbin.Enforcer) error {
    _, _ = e.AddPolicy("role_admin", "/api/v1/secure/*", "(GET|POST|PUT|DELETE)")
    _, _ = e.AddPolicy("role_user", "/api/v1/secure/profile", "GET")
    _, _ = e.AddPolicy("finance", "/api/v1/secure/report", "GET")
    _, _ = e.AddGroupingPolicy("alice", "role_admin")
    _, _ = e.AddGroupingPolicy("bob", "role_user")
    return e.SavePolicy()
}
