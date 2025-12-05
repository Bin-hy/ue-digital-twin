package security

import (
    "github.com/casbin/casbin/v2"
    "github.com/casbin/gorm-adapter/v3"
    "gorm.io/gorm"
)

func New(g *gorm.DB, modelPath string) (*casbin.Enforcer, error) {
    a, err := gormadapter.NewAdapterByDB(g)
    if err != nil {
        return nil, err
    }
    e, err := casbin.NewEnforcer(modelPath, a)
    if err != nil {
        return nil, err
    }
    err = e.LoadPolicy()
    if err != nil {
        return nil, err
    }
    return e, nil
}
