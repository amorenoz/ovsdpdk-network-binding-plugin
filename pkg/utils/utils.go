/*
 * This file is part of the KubeVirt project
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Copyright 2025 Red Hat, Inc.
 *
 */

package utils

import (
	"fmt"
	"strconv"
	"strings"

	libvirtxml "libvirt.org/go/libvirtxml"
)

// User-defined aliases must have this prefix.
const userAliasPrefix = "ua-"

// NewUserDefinedAlias returns a DomainAlias automatically prepending
// the prefix.
func NewUserDefinedAlias(name string) *libvirtxml.DomainAlias {
	return &libvirtxml.DomainAlias{Name: userAliasPrefix + name}
}

// AliasName returns the logical name of an alias, stripping the prefix
// if present.
func AliasName(alias *libvirtxml.DomainAlias) string {
	if alias == nil {
		return ""
	}
	return strings.TrimPrefix(alias.Name, userAliasPrefix)
}

// NewPCIAddress parses a PCI address string in the format "domain:bus:slot.function"
// (e.g. "0000:02:02.0") into a libvirtxml.DomainAddressPCI.
func NewPCIAddress(addr string) (*libvirtxml.DomainAddressPCI, error) {
	// Expected format: DDDD:BB:SS.F
	parts := strings.Split(addr, ":")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid PCI address format %q: expected DDDD:BB:SS.F", addr)
	}

	domainVal, err := strconv.ParseUint(parts[0], 16, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid PCI domain %q: %v", parts[0], err)
	}

	busVal, err := strconv.ParseUint(parts[1], 16, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid PCI bus %q: %v", parts[1], err)
	}

	slotFunc := strings.Split(parts[2], ".")
	if len(slotFunc) != 2 {
		return nil, fmt.Errorf("invalid PCI slot.function %q: expected SS.F", parts[2])
	}

	slotVal, err := strconv.ParseUint(slotFunc[0], 16, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid PCI slot %q: %v", slotFunc[0], err)
	}

	funcVal, err := strconv.ParseUint(slotFunc[1], 16, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid PCI function %q: %v", slotFunc[1], err)
	}

	d := uint(domainVal)
	b := uint(busVal)
	s := uint(slotVal)
	f := uint(funcVal)

	return &libvirtxml.DomainAddressPCI{
		Domain:   &d,
		Bus:      &b,
		Slot:     &s,
		Function: &f,
	}, nil
}

// EnsureSharedMemoryBacking ensures the domain has shared memory backing.
func EnsureSharedMemoryBacking(domain *libvirtxml.Domain) {
	if domain.MemoryBacking == nil {
		domain.MemoryBacking = &libvirtxml.DomainMemoryBacking{
			MemoryAccess: &libvirtxml.DomainMemoryAccess{Mode: "shared"},
		}
		return
	}

	if domain.MemoryBacking.MemoryAccess == nil {
		domain.MemoryBacking.MemoryAccess = &libvirtxml.DomainMemoryAccess{Mode: "shared"}
		return
	}

	if domain.MemoryBacking.MemoryAccess.Mode != "shared" {
		domain.MemoryBacking.MemoryAccess.Mode = "shared"
	}
}
