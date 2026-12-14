// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package app

import (
	"reflect"
	"sync"
)

// EventBus is a small in-process publish/subscribe hub that replaces the
// Wails runtime event system for the native Fyne frontend.
type EventBus struct {
	mu   sync.RWMutex
	subs map[string][]func(any)
}

func NewEventBus() *EventBus {
	return &EventBus{subs: make(map[string][]func(any))}
}

// Subscribe registers a handler for a topic and returns an unsubscribe func.
func (b *EventBus) Subscribe(topic string, handler func(any)) func() {
	b.mu.Lock()
	b.subs[topic] = append(b.subs[topic], handler)
	b.mu.Unlock()

	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		list := b.subs[topic]
		target := reflect.ValueOf(handler).Pointer()
		for i, fn := range list {
			if reflect.ValueOf(fn).Pointer() == target {
				list = append(list[:i], list[i+1:]...)
				break
			}
		}
		if len(list) == 0 {
			delete(b.subs, topic)
		} else {
			b.subs[topic] = list
		}
	}
}

// Emit delivers data to every subscriber of the topic. It is safe to call
// from any goroutine.
func (b *EventBus) Emit(topic string, data any) {
	b.mu.RLock()
	list := append([]func(any){}, b.subs[topic]...)
	b.mu.RUnlock()

	for _, fn := range list {
		fn(data)
	}
}

var Events = NewEventBus()
