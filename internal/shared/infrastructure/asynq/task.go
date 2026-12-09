package asynq_

import (
    "errors"
    "fmt"
    "strings"
)

type TaskType struct {
    Name   string `json:"name"`
    Domain string `json:"domain"`
}

// TypeName builds the asynq type string, e.g. "identity:email:verification".
func (t TaskType) TypeName() string {
    return fmt.Sprintf("%s:%s", t.Domain, t.Name)
}

// Validate rejects empty parts, which would produce a malformed type string.
func (t TaskType) Validate() error {
    if strings.TrimSpace(t.Name) == "" || strings.TrimSpace(t.Domain) == "" {
        return errors.New("asynq_: task type needs both a name and a domain")
    }
    return nil
}

func NewTaskType(name, domain string) (TaskType, error) {
    t := TaskType{Name: name, Domain: domain}
    if err := t.Validate(); err != nil {
        return TaskType{}, err
    }
    return t, nil
}

func MustTaskType(name, domain string) TaskType {
    t, err := NewTaskType(name, domain)
    if err != nil {
        panic(err)
    }
    return t
}