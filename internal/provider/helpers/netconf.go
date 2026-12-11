// Copyright © 2025 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package helpers

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-netconf"
	"github.com/netascode/xmldot"
)

// Pre-compiled regular expressions for performance
var (
	xpathPredicateRegex = regexp.MustCompile(`\[[^\]]*\]`)
	namespaceRegex      = regexp.MustCompile(`[a-zA-Z0-9\-]+:`)
	predicatePattern    = regexp.MustCompile(`\[([^\]]+)\]`)
)

// Namespace base URL for Cisco YANG models
const namespaceBaseURL = "http://cisco.com/ns/yang/"

// namespaceExceptions maps namespace prefixes to their full namespace URLs
// for modules that don't follow the standard pattern
var namespaceExceptions = map[string]string{
	"Cisco-IOS-XE-template": "http://cisco.com/ns/yang/ios-xe/template",
}

// AcquireNetconfLock acquires the appropriate lock for a NETCONF operation.
//
// Lock strategy based on reuseConnection and operation type:
// - When reuseConnection=false: Lock for ALL operations (serializes everything including Close)
// - When reuseConnection=true && isWrite=true: Lock for WRITE operations (Lock/EditConfig/Commit sequence)
// - When reuseConnection=true && isWrite=false: NO lock for READ operations (concurrent reads allowed)
//
// This prevents issues:
// - When reuse disabled: Prevents concurrent Close() attempts on same connection
// - When reuse enabled: Serializes write sequences but allows concurrent reads
//
// Returns true if lock was acquired, false if not acquired.
//
// Usage:
//
//	locked := helpers.AcquireNetconfLock(opMutex, reuseConnection, isWrite)
//	if locked {
//	    defer opMutex.Unlock()
//	}
//	defer helpers.CloseNetconfConnection(ctx, client, reuseConnection)
func AcquireNetconfLock(opMutex *sync.Mutex, reuseConnection bool, isWrite bool) bool {
	// Serialize all operations when reuse disabled (prevent concurrent Close)
	if !reuseConnection {
		opMutex.Lock()
		return true
	}

	// When reuse enabled, only serialize write operations
	// Read operations can run concurrently
	if isWrite {
		opMutex.Lock()
		return true
	}

	return false
}

// CloseNetconfConnection safely closes a NETCONF connection if reuse is disabled.
//
// IMPORTANT: This must be called with the operation mutex still held (deferred after AcquireNetconfLock)
// to prevent concurrent close attempts.
//
// Usage:
//
//	defer helpers.CloseNetconfConnection(ctx, device.NetconfClient, device.ReuseConnection)
func CloseNetconfConnection(ctx context.Context, client *netconf.Client, reuseConnection bool) {
	if reuseConnection {
		return // Keep connection open for reuse
	}

	// Close the connection (mutex already held by caller)
	if err := client.Close(); err != nil {
		// Log error but don't fail - connection cleanup is best-effort
		tflog.Warn(ctx, fmt.Sprintf("Failed to close NETCONF connection: %s", err))
	}
}

// FormatNetconfError extracts detailed error information from a NETCONF error
func FormatNetconfError(err error) string {
	if netconfErr, ok := err.(*netconf.NetconfError); ok {
		var details strings.Builder
		details.WriteString(netconfErr.Message)

		// Add detailed error information from each ErrorModel
		for i, e := range netconfErr.Errors {
			if i == 0 {
				details.WriteString("\n\nError Details:")
			}
			details.WriteString(fmt.Sprintf("\n  [%d] ", i+1))

			if e.ErrorMessage != "" {
				details.WriteString(e.ErrorMessage)
			}

			if e.ErrorPath != "" {
				details.WriteString(fmt.Sprintf(" (path: %s)", e.ErrorPath))
			}

			if e.ErrorType != "" || e.ErrorTag != "" {
				details.WriteString(fmt.Sprintf(" [type=%s, tag=%s]", e.ErrorType, e.ErrorTag))
			}

			if e.ErrorInfo != "" {
				details.WriteString(fmt.Sprintf("\n      Info: %s", e.ErrorInfo))
			}
		}

		return details.String()
	}
	return err.Error()
}

// EditConfig edits the configuration on the device
// If the server supports the candidate capability, it will edit the configuration in the candidate datastore
// and commit it to the running datastore if commit is true.
// If the server does not support the candidate capability, it will edit the configuration in the running datastore.
//
// IMPORTANT: When connection reuse is enabled, callers MUST serialize calls to EditConfig using an
// application-level mutex that also covers ManageNetconfConnection(). This prevents concurrent goroutines
// from attempting to acquire NETCONF datastore locks simultaneously on the same session.
//
// Parameters:
//   - ctx: context.Context
//   - client: *netconf.Client
//   - body: string
//   - commit: bool
func EditConfig(ctx context.Context, client *netconf.Client, body string, commit bool) error {
	// Ensure connection is open before checking capabilities
	// With lazy connections, Open() is idempotent and safe to call multiple times
	if err := client.Open(); err != nil {
		return fmt.Errorf("failed to open NETCONF connection: %w", err)
	}

	candidate := client.ServerHasCapability("urn:ietf:params:netconf:capability:candidate:1.0")

	if candidate {
		if commit {
			// Lock running datastore
			if _, err := client.Lock(ctx, "running"); err != nil {
				return fmt.Errorf("failed to lock running datastore: %s", FormatNetconfError(err))
			}
			defer client.Unlock(ctx, "running")

			// Lock candidate datastore
			if _, err := client.Lock(ctx, "candidate"); err != nil {
				return fmt.Errorf("failed to lock candidate datastore: %s", FormatNetconfError(err))
			}
			defer client.Unlock(ctx, "candidate")
		}

		if _, err := client.EditConfig(ctx, "candidate", body); err != nil {
			return fmt.Errorf("failed to edit config: %s", FormatNetconfError(err))
		}

		if commit {
			if _, err := client.Commit(ctx); err != nil {
				return fmt.Errorf("failed to commit config: %s", FormatNetconfError(err))
			}
		}
	} else {
		// Lock running datastore
		if _, err := client.Lock(ctx, "running"); err != nil {
			return fmt.Errorf("failed to lock running datastore: %s", FormatNetconfError(err))
		}
		defer client.Unlock(ctx, "running")

		if _, err := client.EditConfig(ctx, "running", body); err != nil {
			return fmt.Errorf("failed to edit config: %s", FormatNetconfError(err))
		}
	}
	return nil
}

// Commit commits the candidate datastore to the running datastore
func Commit(ctx context.Context, client *netconf.Client) error {
	if err := client.Open(); err != nil {
		return fmt.Errorf("failed to open NETCONF connection: %w", err)
	}

	candidate := client.ServerHasCapability("urn:ietf:params:netconf:capability:candidate:1.0")

	if candidate {
		// Lock running datastore
		if _, err := client.Lock(ctx, "running"); err != nil {
			return fmt.Errorf("failed to lock running datastore: %s", FormatNetconfError(err))
		}
		defer client.Unlock(ctx, "running")

		if _, err := client.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit config: %s", FormatNetconfError(err))
		}
	}
	return nil
}

// SaveConfig saves the running configuration to startup configuration.
// This is equivalent to 'copy running-config startup-config' in the CLI.
// Uses the cisco-ia:save-config RPC operation.
func SaveConfig(ctx context.Context, client *netconf.Client) error {
	// Ensure connection is open
	if err := client.Open(); err != nil {
		return fmt.Errorf("failed to open NETCONF connection: %w", err)
	}

	// Build NETCONF body for save-config RPC
	body := netconf.Body{}
	body = SetFromXPath(body, "/cisco-ia:save-config", "")
	body = body.SetAttr("save-config", "xmlns", "http://cisco.com/yang/cisco-ia")

	// Execute the save-config RPC
	if _, err := client.RPC(ctx, body.Res()); err != nil {
		return fmt.Errorf("failed to save config: %s", FormatNetconfError(err))
	}

	return nil
}

// GetXpathFilter creates a NETCONF XPath filter with namespace prefixes removed.
// It processes the XPath expression to strip namespace prefixes from both element names
// and predicate key names, preserving the path structure.
//
// Supports the same XPath formats as SetFromXPath and GetFromXPath:
//   - Paths with namespace prefixes: /Cisco-IOS-XE-native:native/interface
//   - Single predicates: /native/interface[name='GigabitEthernet1']
//   - Multiple predicates: /native/interface[name='Gi1'][vrf='VRF1']
//   - Nested paths: /native/interface[name='Gi1']/ip/address
//   - Values with slashes: /native/interface[name='GigabitEthernet1/0/1']
//   - Predicates with namespace prefixes: /Cisco-IOS-XE-native:interface[Cisco-IOS-XE-native:name='Gi1']
//
// Example transformations:
//
//	Input:  "/Cisco-IOS-XE-native:native/aaa"
//	Output: netconf.Filter{Type: "xpath", Content: "/native/aaa"}
//
//	Input:  "/Cisco-IOS-XE-native:native/interface[Cisco-IOS-XE-native:name='Gi1']/Cisco-IOS-XE-native:ip"
//	Output: netconf.Filter{Type: "xpath", Content: "/native/interface[name='Gi1']/ip"}
//
//	Input:  "/native/interface[name='GigabitEthernet1/0/1']"
//	Output: netconf.Filter{Type: "xpath", Content: "/native/interface[name='GigabitEthernet1/0/1']"}
func GetXpathFilter(xPath string) netconf.Filter {
	// Remove leading slash if present
	xPath = strings.TrimPrefix(xPath, "/")

	// Split into segments while respecting bracket boundaries
	segments := splitXPathSegments(xPath)

	// Process each segment to remove namespace prefixes
	processedSegments := make([]string, 0, len(segments))
	for _, segment := range segments {
		elementName, keys := parseXPathSegment(segment)

		// Remove namespace prefix from element name
		elementName = removeNamespacePrefix(elementName)

		// Reconstruct segment with predicates
		if len(keys) > 0 {
			// Build predicates in order
			predicates := make([]string, 0, len(keys))
			for _, kv := range keys {
				// Remove namespace prefix from key name
				keyName := removeNamespacePrefix(kv.Key)
				predicates = append(predicates, fmt.Sprintf("%s='%s'", keyName, kv.Value))
			}
			// Reconstruct segment with all predicates
			reconstructed := elementName
			for _, pred := range predicates {
				reconstructed += "[" + pred + "]"
			}
			processedSegments = append(processedSegments, reconstructed)
		} else {
			processedSegments = append(processedSegments, elementName)
		}
	}

	// Join segments back with slashes
	cleanedPath := "/" + strings.Join(processedSegments, "/")
	return netconf.XPathFilter(cleanedPath)
}

// KeyValue represents a key-value pair with preserved order
type KeyValue struct {
	Key   string
	Value string
}

// dotPath converts a YANG path to a dot path by removing XPath predicates (keys) and namespace prefixes.
// Example: "Cisco-IOS-XE-native:interface/GigabitEthernet[name]/description" -> "interface.GigabitEthernet.description"
func dotPath(path string) string {
	// Remove XPath predicates like [name='value'] or [name]
	path = xpathPredicateRegex.ReplaceAllString(path, "")

	path = strings.ReplaceAll(path, "/", ".")

	// Remove namespace prefixes like "Cisco-IOS-XE-native:" or "Cisco-IOS-XE-bgp:"
	return namespaceRegex.ReplaceAllString(path, "")
}

// removeNamespacePrefix removes the namespace prefix from a single element or attribute name.
// Example: "Cisco-IOS-XE-native:interface" -> "interface"
func removeNamespacePrefix(name string) string {
	if idx := strings.Index(name, ":"); idx != -1 {
		return name[idx+1:]
	}
	return name
}

// setWithNamespaces sets a value in the netconf body and automatically adds
// namespace declarations for any prefixes found in the path.
func setWithNamespaces(body netconf.Body, fullPath string, value any) netconf.Body {
	// Set the value
	body = body.Set(dotPath(fullPath), value)

	// Extract and add namespace declarations
	body = augmentNamespaces(body, fullPath)

	return body
}

// augmentNamespaces walks through the path and adds namespace declarations
// to elements where prefixes appear, checking the current body to avoid duplicates.
// When multiple sibling elements exist at the same path, adds namespace to all of them.
func augmentNamespaces(body netconf.Body, path string) netconf.Body {
	segments := splitDotSegments(path)
	pathWithoutPrefix := make([]string, 0, len(segments))

	for _, segment := range segments {
		// Strip prefix from segment and add to path
		cleanSegment := removeNamespacePrefix(segment)
		// Also strip XPath predicates like [key='value']
		// This prevents malformed paths like "standard[name=SACL1].@xmlns"
		if idx := strings.IndexByte(cleanSegment, '['); idx != -1 {
			cleanSegment = cleanSegment[:idx]
		}
		pathWithoutPrefix = append(pathWithoutPrefix, cleanSegment)

		// If this segment has a namespace prefix, add xmlns declaration
		// Only check for namespace prefix before any predicate bracket to avoid
		// misinterpreting colons in values (like IPv6 addresses) as namespace separators
		segmentBeforePredicate := segment
		if bracketIdx := strings.IndexByte(segment, '['); bracketIdx != -1 {
			segmentBeforePredicate = segment[:bracketIdx]
		}
		if idx := strings.Index(segmentBeforePredicate, ":"); idx != -1 {
			prefix := segmentBeforePredicate[:idx]
			currentPath := strings.Join(pathWithoutPrefix, ".")

			// Check for namespace exceptions first
			namespace, ok := namespaceExceptions[prefix]
			if !ok {
				// Use default pattern if no exception exists
				namespace = namespaceBaseURL + prefix
			}

			// Check if there are multiple elements at this path
			countPath := currentPath + ".#"
			count := xmldot.Get(body.Res(), countPath).Int()

			if count > 1 {
				// Multiple elements - add namespace to all that don't have it
				for i := 0; i < int(count); i++ {
					indexedXmlnsPath := fmt.Sprintf("%s.%d.@xmlns", currentPath, i)
					if !xmldot.Get(body.Res(), indexedXmlnsPath).Exists() {
						body = body.Set(indexedXmlnsPath, namespace)
					}
				}
			} else {
				// Single element or first element
				xmlnsPath := currentPath + ".@xmlns"
				if !xmldot.Get(body.Res(), xmlnsPath).Exists() {
					body = body.Set(xmlnsPath, namespace)
				}
			}
		}
	}

	return body
}

// splitDotSegments splits a dot-notation path into segments while respecting bracket boundaries.
// This prevents splitting on dots inside predicates like Port-channel[name=10.666]
func splitDotSegments(path string) []string {
	segments := []string{}
	var currentSegment strings.Builder
	bracketDepth := 0

	for _, char := range path {
		switch char {
		case '[':
			bracketDepth++
			currentSegment.WriteRune(char)
		case ']':
			bracketDepth--
			currentSegment.WriteRune(char)
		case '.':
			if bracketDepth == 0 {
				if currentSegment.Len() > 0 {
					segments = append(segments, currentSegment.String())
					currentSegment.Reset()
				}
			} else {
				currentSegment.WriteRune(char)
			}
		default:
			currentSegment.WriteRune(char)
		}
	}

	if currentSegment.Len() > 0 {
		segments = append(segments, currentSegment.String())
	}

	return segments
}

// splitXPathSegments splits an XPath into segments while respecting bracket boundaries.
// This prevents splitting on forward slashes inside predicates like [name='GigabitEthernet1/0/1']
func splitXPathSegments(xPath string) []string {
	segments := []string{}
	var currentSegment strings.Builder
	bracketDepth := 0

	for _, char := range xPath {
		switch char {
		case '[':
			bracketDepth++
			currentSegment.WriteRune(char)
		case ']':
			bracketDepth--
			currentSegment.WriteRune(char)
		case '/':
			if bracketDepth == 0 {
				// We're not inside brackets, so this is a segment separator
				if currentSegment.Len() > 0 {
					segments = append(segments, currentSegment.String())
					currentSegment.Reset()
				}
			} else {
				// We're inside brackets, so this is part of a predicate value
				currentSegment.WriteRune(char)
			}
		default:
			currentSegment.WriteRune(char)
		}
	}

	// Add the last segment if there's anything left
	if currentSegment.Len() > 0 {
		segments = append(segments, currentSegment.String())
	}

	return segments
}

// SiblingAction represents the type of action needed for handling sibling elements
type SiblingAction int

const (
	// SiblingActionNew indicates this is the first element (use normal Set)
	SiblingActionNew SiblingAction = iota
	// SiblingActionUpdate indicates we found an existing element with matching keys
	SiblingActionUpdate
	// SiblingActionAppend indicates we need to append a new sibling (use SetRaw)
	SiblingActionAppend
)

// SiblingResult contains information about how to handle a sibling element
type SiblingResult struct {
	Action SiblingAction
	Index  int // The index of existing element (for Update) or -1
}

// buildXPathStructure is a helper that creates all elements in an XPath, including keys and namespaces.
// Returns the body with the structure created and the path segments for further processing.
// The ensureStructure parameter controls whether an empty element should be created at the final path
// if it doesn't already exist. Set to false when a value will be immediately set afterward.
func buildXPathStructure(body netconf.Body, xPath string, ensureStructure bool) (netconf.Body, []string) {
	// Remove leading slash if present
	xPath = strings.TrimPrefix(xPath, "/")

	// Split into segments while respecting bracket boundaries
	segments := splitXPathSegments(xPath)

	// Build path incrementally, creating each element
	// pathSegments stores cleaned element names (no namespaces) for xmldot paths
	// originalSegments stores original element names with namespaces for namespace augmentation
	pathSegments := make([]string, 0, len(segments))
	originalSegments := make([]string, 0, len(segments))

	for segIdx, segment := range segments {
		// Parse segment: element[key='value'][key2='value2'] -> element, []KeyValue
		elementName, keys := parseXPathSegment(segment)
		cleanElementName := removeNamespacePrefix(elementName)

		// For segments with keys (list elements), handle sibling elements properly
		if len(keys) > 0 {
			parentPath := ""
			if len(pathSegments) > 0 {
				parentPath = strings.Join(pathSegments, ".")
			}

			// Check how to handle this sibling element
			result := findSiblingInfo(body, parentPath, cleanElementName, keys)

			switch result.Action {
			case SiblingActionNew:
				// First element - use element name directly
				pathSegments = append(pathSegments, cleanElementName)
				originalSegments = append(originalSegments, elementName)
				fullPath := strings.Join(pathSegments, ".")
				originalFullPath := strings.Join(originalSegments, ".")

				// Set all key values using normal Set
				for _, kv := range keys {
					if kv.Key == "." {
						// Leaf-list: set the text content of the element directly
						body = body.Set(dotPath(fullPath), kv.Value)
						body = augmentNamespaces(body, originalFullPath)
					} else {
						keyPath := fullPath + "." + kv.Key
						originalKeyPath := originalFullPath + "." + kv.Key
						body = body.Set(dotPath(keyPath), kv.Value)
						body = augmentNamespaces(body, originalKeyPath)
					}
				}

			case SiblingActionUpdate:
				// Found existing element with matching keys - use indexed path
				pathSegments = append(pathSegments, fmt.Sprintf("%s.%d", cleanElementName, result.Index))
				originalSegments = append(originalSegments, elementName)
				// Keys already set, no need to set again

			case SiblingActionAppend:
				// Need to append a new sibling element using SetRaw
				// Build the element XML for all remaining segments
				remainingSegments := segments[segIdx:]
				body, pathSegments = appendSiblingElement(body, pathSegments, remainingSegments, ensureStructure)
				// Return early since we've handled all remaining segments
				return body, pathSegments
			}
		} else {
			// No keys - just add element name
			pathSegments = append(pathSegments, cleanElementName)
			originalSegments = append(originalSegments, elementName)
		}
	}

	// Optionally ensure the complete path structure exists, including non-predicate elements.
	// Only create the structure if requested and if it doesn't already exist.
	if ensureStructure && len(pathSegments) > 0 {
		fullPath := strings.Join(pathSegments, ".")
		originalFullPath := strings.Join(originalSegments, ".")
		existingContent := xmldot.Get(body.Res(), dotPath(fullPath)).String()
		if existingContent == "" {
			// Path doesn't exist yet, create it and augment namespaces
			body = body.Set(dotPath(fullPath), "")
			body = augmentNamespaces(body, originalFullPath)
		}
	}

	return body, pathSegments
}

// findSiblingInfo analyzes the current body to determine how to handle a list element.
// Returns SiblingResult indicating whether this is a new element, an update to existing, or needs append.
func findSiblingInfo(body netconf.Body, parentPath, elementName string, keys []KeyValue) SiblingResult {
	basePath := elementName
	if parentPath != "" {
		basePath = parentPath + "." + elementName
	}

	// Check how many elements exist using the .# syntax
	countPath := basePath + ".#"
	count := xmldot.Get(body.Res(), countPath).Int()

	// For leaf-list predicates ([.=value]), the "." key refers to the text content
	// of the element itself. xmldot accesses text content via the element path directly
	// (not with a ".key" suffix).
	isLeafList := len(keys) == 1 && keys[0].Key == "."

	// If count is 0 but element might exist as single (non-array), check directly
	if count == 0 {
		// Check if a single element exists by looking for any key
		if len(keys) > 0 {
			var checkExists string
			if isLeafList {
				checkExists = basePath
			} else {
				checkExists = basePath + "." + keys[0].Key
			}
			if xmldot.Get(body.Res(), checkExists).Exists() {
				// Single element exists - check if keys match
				allMatch := true
				for _, kv := range keys {
					var checkPath string
					if kv.Key == "." {
						checkPath = basePath
					} else {
						checkPath = basePath + "." + kv.Key
					}
					if xmldot.Get(body.Res(), checkPath).String() != kv.Value {
						allMatch = false
						break
					}
				}
				if allMatch {
					// Keys match - this is an update to the existing element
					return SiblingResult{Action: SiblingActionUpdate, Index: 0}
				}
				// Keys don't match - need to append a sibling
				return SiblingResult{Action: SiblingActionAppend, Index: -1}
			}
		}
		// No existing elements - this will be the first
		return SiblingResult{Action: SiblingActionNew, Index: -1}
	}

	// Multiple elements exist - search for matching keys
	for i := 0; i < int(count); i++ {
		allKeysMatch := true
		for _, kv := range keys {
			var keyPath string
			if kv.Key == "." {
				keyPath = fmt.Sprintf("%s.%d", basePath, i)
			} else {
				keyPath = fmt.Sprintf("%s.%d.%s", basePath, i, kv.Key)
			}
			existingValue := xmldot.Get(body.Res(), keyPath).String()
			if existingValue != kv.Value {
				allKeysMatch = false
				break
			}
		}
		if allKeysMatch {
			// Found existing element with matching keys
			return SiblingResult{Action: SiblingActionUpdate, Index: i}
		}
	}

	// No matching element found - need to append a sibling
	return SiblingResult{Action: SiblingActionAppend, Index: -1}
}

// appendSiblingElement appends a new sibling element to the parent using SetRaw.
// This is needed because xmldot doesn't support creating siblings using indexed Set paths.
func appendSiblingElement(body netconf.Body, parentPathSegments []string, remainingSegments []string, ensureStructure bool) (netconf.Body, []string) {
	if len(remainingSegments) == 0 {
		return body, parentPathSegments
	}

	// Parse the first remaining segment (the sibling element we're adding)
	firstSegment := remainingSegments[0]
	elementName, keys := parseXPathSegment(firstSegment)
	cleanElementName := removeNamespacePrefix(elementName)

	// Build the path segments that will be returned
	resultPathSegments := make([]string, len(parentPathSegments))
	copy(resultPathSegments, parentPathSegments)

	// Build the inner XML content for the new element
	var innerXML strings.Builder

	// Add keys to the inner XML
	for _, kv := range keys {
		if kv.Key == "." {
			// Leaf-list: the "." key means "self" in XPath — the value is the
			// text content of the element itself, not a child element.
			innerXML.WriteString(html.EscapeString(kv.Value))
		} else {
			innerXML.WriteString(fmt.Sprintf("<%s>%s</%s>", kv.Key, html.EscapeString(kv.Value), kv.Key))
		}
	}

	// A trailing segment may address a key element of the new sibling that has already been written
	// from the predicate above, e.g. "/interface/GigabitEthernet[name='4']/name". Writing it a
	// second time would leave a duplicate, empty key element behind, so the existing one is reused.
	skipNestedKeyElement := false
	if len(remainingSegments) == 2 {
		nestedElementName, nestedKeys := parseXPathSegment(remainingSegments[1])
		cleanNestedName := removeNamespacePrefix(nestedElementName)
		if len(nestedKeys) == 0 {
			for _, kv := range keys {
				if kv.Key != "." && removeNamespacePrefix(kv.Key) == cleanNestedName {
					skipNestedKeyElement = true
					break
				}
			}
		}
	}

	// Process any nested segments after the first one
	nestedPathSegments := []string{cleanElementName}
	if len(remainingSegments) > 1 {
		// Build nested structure
		for _, nestedSegment := range remainingSegments[1:] {
			nestedElementName, nestedKeys := parseXPathSegment(nestedSegment)
			cleanNestedName := removeNamespacePrefix(nestedElementName)
			nestedPathSegments = append(nestedPathSegments, cleanNestedName)

			if skipNestedKeyElement {
				continue
			}

			// Start nested element
			innerXML.WriteString(fmt.Sprintf("<%s>", cleanNestedName))

			// Add nested keys
			for _, kv := range nestedKeys {
				innerXML.WriteString(fmt.Sprintf("<%s>%s</%s>", kv.Key, html.EscapeString(kv.Value), kv.Key))
			}
		}

		// Close nested elements in reverse order (except the outermost which is closed separately)
		if !skipNestedKeyElement {
			for i := len(remainingSegments) - 1; i > 0; i-- {
				nestedElementName, _ := parseXPathSegment(remainingSegments[i])
				cleanNestedName := removeNamespacePrefix(nestedElementName)
				innerXML.WriteString(fmt.Sprintf("</%s>", cleanNestedName))
			}
		}
	}

	// Build the complete element XML
	elementXML := fmt.Sprintf("<%s>%s</%s>", cleanElementName, innerXML.String(), cleanElementName)

	// Get the parent path for SetRaw
	parentPath := ""
	if len(parentPathSegments) > 0 {
		parentPath = strings.Join(parentPathSegments, ".")
	}

	// Get existing content at parent and append the new element
	if parentPath != "" {
		existingContent := xmldot.Get(body.Res(), parentPath).Raw
		newContent := existingContent + elementXML
		body = body.SetRaw(parentPath, newContent)
	} else {
		// No parent - append at root level
		existingXML := body.Res()
		if existingXML != "" {
			body = netconf.NewBody(existingXML + elementXML)
		} else {
			body = netconf.NewBody(elementXML)
		}
	}

	// Determine the index of the newly added element
	basePath := cleanElementName
	if parentPath != "" {
		basePath = parentPath + "." + cleanElementName
	}
	newCount := xmldot.Get(body.Res(), basePath+".#").Int()
	newIndex := int(newCount) - 1
	if newIndex < 0 {
		newIndex = 0
	}

	// Build the result path with the new element's index
	resultPathSegments = append(resultPathSegments, fmt.Sprintf("%s.%d", cleanElementName, newIndex))

	// Add nested path segments
	if len(nestedPathSegments) > 1 {
		resultPathSegments = append(resultPathSegments, nestedPathSegments[1:]...)
	}

	// Add namespace declarations
	fullXPath := strings.Join(remainingSegments, "/")
	if parentPath != "" {
		fullXPath = parentPath + "/" + fullXPath
	}
	body = augmentNamespaces(body, strings.ReplaceAll(fullXPath, "/", "."))

	return body, resultPathSegments
}

// parseXPathSegment parses an XPath segment with single or multiple keys
// Supports formats:
//   - element[key='value']
//   - element[key1='value1'][key2='value2']
//   - element[key1='value1' and key2='value2']
//
// Returns: (elementName, []KeyValue) - order is preserved from the XPath
func parseXPathSegment(segment string) (string, []KeyValue) {
	// Check for predicate: element[...]
	if idx := strings.Index(segment, "["); idx != -1 {
		elementName := segment[:idx]
		keys := make([]KeyValue, 0)

		// Extract all predicates - handle both [key1='val1'][key2='val2'] and [key1='val1' and key2='val2']
		remainingPredicates := segment[idx:]

		// Use pre-compiled pattern to match predicates: [anything]
		predicates := predicatePattern.FindAllStringSubmatch(remainingPredicates, -1)

		for _, match := range predicates {
			if len(match) > 1 {
				predicate := match[1]

				// Split by 'and' to handle combined predicates
				conditions := strings.Split(predicate, " and ")
				for _, condition := range conditions {
					// Parse each condition: key='value' or key="value"
					if eqIdx := strings.Index(condition, "="); eqIdx != -1 {
						keyName := strings.TrimSpace(condition[:eqIdx])
						value := condition[eqIdx+1:]
						// Remove quotes
						keyValue := strings.Trim(value, `'"`)
						keys = append(keys, KeyValue{Key: keyName, Value: keyValue})
					}
				}
			}
		}

		return elementName, keys
	}

	// No predicate
	return segment, nil
}

// RemoveFromXPath creates all elements in an XPath with an operation="remove" attribute
// on the last element for NETCONF delete operations.
// Supports the same XPath formats as SetFromXPath.
//
// Example: /native/interface[name='Gi1']/ip/address
// Creates: <native><interface><name>Gi1</name><ip><address operation="remove"/></ip></interface></native>
func RemoveFromXPath(body netconf.Body, xPath string) netconf.Body {
	// Build the structure and set operation="remove" on the last element
	body, pathSegments := buildXPathStructure(body, xPath, false)

	// Set operation="remove" on the last element
	if len(pathSegments) > 0 {
		targetPath := strings.Join(pathSegments, ".")
		operationPath := targetPath + ".@operation"
		// Set the operation attribute using cleaned path
		body = body.Set(dotPath(operationPath), "remove")
		// Add namespace declarations using the original xPath converted to dot path format
		// augmentNamespaces expects dot-separated paths, not XPath with slashes
		dotXPath := strings.ReplaceAll(strings.TrimPrefix(xPath, "/"), "/", ".")
		body = augmentNamespaces(body, dotXPath)
	}

	// Clean up any redundant child operations
	body = CleanupRedundantRemoveOperations(body)

	return body
}

// DeleteFromXPath builds a NETCONF body structure for deleting an element using operation="delete".
// Unlike RemoveFromXPath (operation="remove"), this will FAIL if the element doesn't exist.
// This is useful when you need to ensure an element is explicitly deleted (e.g., for IOS-XE
// spanning-tree VLANs where deleting results in "no spanning-tree vlan X").
//
// Example: /native/spanning-tree/vlan[id='40']
// Creates: <native><spanning-tree><vlan operation="delete"><id>40</id></vlan></spanning-tree></native>
func DeleteFromXPath(body netconf.Body, xPath string) netconf.Body {
	// Build the structure and set operation="delete" on the last element
	body, pathSegments := buildXPathStructure(body, xPath, false)

	// Set operation="delete" on the last element
	if len(pathSegments) > 0 {
		targetPath := strings.Join(pathSegments, ".")
		operationPath := targetPath + ".@operation"
		// Set the operation attribute using cleaned path
		body = body.Set(dotPath(operationPath), "delete")
		// Add namespace declarations using the original xPath converted to dot path format
		// augmentNamespaces expects dot-separated paths, not XPath with slashes
		dotXPath := strings.ReplaceAll(strings.TrimPrefix(xPath, "/"), "/", ".")
		body = augmentNamespaces(body, dotXPath)
	}

	return body
}

// RemoveFromXPathMulti batches multiple RemoveFromXPath calls into a single
// read+write pass on the body, instead of one read+write per xPath.
//
// Background: RemoveFromXPath (via appendSiblingElement) handles a new list
// sibling by reading the ENTIRE existing content at the parent path, string-
// concatenating the new element, and writing the whole thing back with SetRaw.
// It also calls augmentNamespaces, which -- once more than one sibling exists --
// loops over every existing sibling to check/set its xmlns attribute. Both of
// these costs scale with the number of siblings already present, so calling
// RemoveFromXPath once per item in a loop (the pattern generated by
// addDeletedItemsXML for removed list entries, e.g. removed VLANs, ACEs,
// neighbors, etc.) is O(n^2) in the number of items. This function does the
// same work but with exactly one read, one write, and one augmentNamespaces
// call for the whole batch, giving O(n) instead.
//
// Callers don't need to guarantee anything about the input: xPaths that don't
// share a common list parent (or that don't contain a list-key predicate at
// all) are simply processed one at a time via RemoveFromXPath, so correctness
// never depends on the batching assumption -- only the performance win does.
// Like findSiblingInfo does for a single call, removals below a list entry that
// already exists in the body are merged into that element, and removals below
// the same entry within the batch share one element, so no two siblings end up
// with the same key. Existing entries are indexed once (indexListEntryEnds), so
// this stays linear.
func RemoveFromXPathMulti(body netconf.Body, xPaths []string) netconf.Body {
	if len(xPaths) == 0 {
		return body
	}
	if len(xPaths) == 1 {
		return RemoveFromXPath(body, xPaths[0])
	}

	type parsedPath struct {
		xPath      string
		segments   []string
		listSegIdx int
	}

	groups := make(map[string][]parsedPath)
	var order []string

	for _, xPath := range xPaths {
		trimmed := strings.TrimPrefix(xPath, "/")
		segments := splitXPathSegments(trimmed)

		listSegIdx := -1
		for i, seg := range segments {
			_, keys := parseXPathSegment(seg)
			if len(keys) > 0 {
				listSegIdx = i
				break
			}
		}

		// No list-key predicate anywhere in the path -- nothing to batch,
		// there's no growing sibling list this could be O(n^2) against.
		if listSegIdx == -1 {
			body = RemoveFromXPath(body, xPath)
			continue
		}

		prefix := strings.Join(segments[:listSegIdx], "/")
		shapeParts := make([]string, 0, len(segments)-listSegIdx)
		for _, seg := range segments[listSegIdx:] {
			name, keys := parseXPathSegment(seg)
			shapeParts = append(shapeParts, fmt.Sprintf("%s(%d)", removeNamespacePrefix(name), len(keys)))
		}
		groupKey := prefix + "||" + strings.Join(shapeParts, "/")

		if _, ok := groups[groupKey]; !ok {
			order = append(order, groupKey)
		}
		groups[groupKey] = append(groups[groupKey], parsedPath{xPath: xPath, segments: segments, listSegIdx: listSegIdx})
	}

	for _, groupKey := range order {
		items := groups[groupKey]
		if len(items) == 1 {
			body = RemoveFromXPath(body, items[0].xPath)
			continue
		}

		first := items[0]
		prefixSegments := first.segments[:first.listSegIdx]

		// Build the clean (namespace-stripped) dot-path for the shared parent
		// directly, rather than via buildXPathStructure(ensureStructure=true):
		// that helper decides whether the path "already exists" by reading its
		// *text value* (.String()), which is empty for a container that holds
		// only child elements (e.g. a sibling like /logging already appended
		// under the same parent) -- indistinguishable from "doesn't exist yet".
		// That false negative causes it to Set the container to "", wiping any
		// content already there. body.SetRaw below auto-creates the parent
		// structure if it's genuinely absent, same as the single-item
		// appendSiblingElement path does, so no separate "ensure" step is needed.
		cleanPrefix := make([]string, 0, len(prefixSegments))
		for _, seg := range prefixSegments {
			name, _ := parseXPathSegment(seg)
			cleanPrefix = append(cleanPrefix, removeNamespacePrefix(name))
		}
		parentPath := strings.Join(cleanPrefix, ".")

		var existingContent string
		if parentPath != "" {
			existingContent = xmldot.Get(body.Res(), parentPath).Raw
		} else {
			existingContent = body.Res()
		}

		listName, listKeys := parseXPathSegment(first.segments[first.listSegIdx])
		listName = removeNamespacePrefix(listName)
		keyNames := make([]string, len(listKeys))
		for i, kv := range listKeys {
			keyNames[i] = removeNamespacePrefix(kv.Key)
		}

		// Group the items by list entry, so that several removals below the same
		// entry (e.g. multiple vlan-ids of one MST instance) end up in a single
		// element instead of one element per removal with the same key.
		type entryRemoval struct {
			items []parsedPath
			whole bool
		}
		entries := make(map[string]*entryRemoval)
		var entryOrder []string
		for _, item := range items {
			_, keys := parseXPathSegment(item.segments[item.listSegIdx])
			values := make([]string, len(keys))
			for i, kv := range keys {
				values[i] = kv.Value
			}
			entryKey := CompositeKey(values...)
			entry, ok := entries[entryKey]
			if !ok {
				entry = &entryRemoval{}
				entries[entryKey] = entry
				entryOrder = append(entryOrder, entryKey)
			}
			entry.items = append(entry.items, item)
			if len(item.segments) == item.listSegIdx+1 {
				entry.whole = true
			}
		}

		// Entries that already exist in the body (e.g. a VLAN that stays
		// declared while its priority is removed) get the removals merged into
		// them rather than a second element with the same key appended.
		existingEnds := indexListEntryEnds(existingContent, listName, keyNames)

		inserts := make(map[int]string)
		var fallback []string
		var newFragments strings.Builder
		for _, entryKey := range entryOrder {
			entry := entries[entryKey]
			end, exists := existingEnds[entryKey]

			if entry.whole {
				if exists {
					// Rare: removing an entry the body also sets. Let the
					// single-path code mark the existing element.
					fallback = append(fallback, entry.items[0].xPath)
					continue
				}
				// Removing the whole entry covers any removals below it.
				for _, item := range entry.items {
					if len(item.segments) == item.listSegIdx+1 {
						newFragments.WriteString(buildRemoveFragment(item.segments[item.listSegIdx:]))
						break
					}
				}
				continue
			}

			var children strings.Builder
			for _, item := range entry.items {
				children.WriteString(buildRemoveFragment(item.segments[item.listSegIdx+1:]))
			}
			if exists {
				inserts[end] += children.String()
				continue
			}

			first := entry.items[0]
			newFragments.WriteString(buildSegmentElement(first.segments[first.listSegIdx], "", children.String()))
		}

		combined := existingContent
		if len(inserts) > 0 {
			offsets := make([]int, 0, len(inserts))
			for offset := range inserts {
				offsets = append(offsets, offset)
			}
			sort.Ints(offsets)
			var merged strings.Builder
			last := 0
			for _, offset := range offsets {
				merged.WriteString(existingContent[last:offset])
				merged.WriteString(inserts[offset])
				last = offset
			}
			merged.WriteString(existingContent[last:])
			combined = merged.String()
		}
		combined += newFragments.String()

		if parentPath != "" {
			body = body.SetRaw(parentPath, combined)
		} else {
			body = netconf.NewBody(combined)
		}

		for _, xPath := range fallback {
			body = RemoveFromXPath(body, xPath)
		}

		// Augment namespaces on the ancestor segments only (containers like
		// "native"). Those are singletons, so augmentNamespaces' counted lookup
		// is safe there. Everything from the list segment down already carries
		// an inline xmlns from buildRemoveFragment -- deliberately, because
		// augmentNamespaces re-scans every sibling by index, which is quadratic
		// per call. Before xmldot v0.6.0 it also silently skipped siblings past
		// the 1000th, producing elements the device rejects as unknown-element.
		if len(prefixSegments) > 0 {
			ancestorDotPath := strings.Join(prefixSegments, ".")
			body = augmentNamespaces(body, ancestorDotPath)
		}
	}

	body = CleanupRedundantRemoveOperations(body)
	return body
}

// buildRemoveFragment builds the nested XML for a chain of XPath segments,
// rendering list-key predicates as child elements the way appendSiblingElement
// does, and marking the deepest (last) element with operation="remove". It is
// the allocation-only counterpart to appendSiblingElement: it never touches a
// shared netconf.Body, so many fragments can be built independently and then
// concatenated and written to the body once (see RemoveFromXPathMulti).
//
// Any segment carrying a namespace prefix gets its xmlns written directly into
// the emitted element. This is deliberate and must not be deferred to
// augmentNamespaces: that function discovers repeated siblings through xmldot's
// counted/indexed queries, and each indexed lookup re-scans the document, so
// backfilling a list of n elements costs O(n^2) per call. Baking the attribute
// in here is O(1) per fragment with no re-scan of the growing document.
//
// Before xmldot v0.6.0 those queries also capped at 1000 results, so for a
// longer list every element past the 1000th was left without an xmlns and the
// device rejected the whole edit-config with unknown-element (#619).
func buildRemoveFragment(segments []string) string {
	if len(segments) == 0 {
		return ""
	}
	if len(segments) == 1 {
		return buildSegmentElement(segments[0], ` operation="remove"`, "")
	}
	return buildSegmentElement(segments[0], "", buildRemoveFragment(segments[1:]))
}

// buildSegmentElement renders a single XPath segment as an element: its list-key predicates become
// key child elements (or the text content for a leaf-list), followed by children. extraAttrs is
// written to the opening tag after the inline xmlns (see buildRemoveFragment).
func buildSegmentElement(segment, extraAttrs, children string) string {
	elementName, keys := parseXPathSegment(segment)
	cleanName := removeNamespacePrefix(elementName)

	// Resolve this segment's namespace (if it is prefixed) and render it as an
	// inline attribute on the opening tag.
	openAttrs := ""
	if idx := strings.Index(elementName, ":"); idx != -1 {
		prefix := elementName[:idx]
		ns, ok := namespaceExceptions[prefix]
		if !ok {
			ns = namespaceBaseURL + prefix
		}
		openAttrs = fmt.Sprintf(` xmlns="%s"`, ns)
	}

	var inner strings.Builder
	for _, kv := range keys {
		if kv.Key == "." {
			inner.WriteString(html.EscapeString(kv.Value))
		} else {
			inner.WriteString(fmt.Sprintf("<%s>%s</%s>", kv.Key, html.EscapeString(kv.Value), kv.Key))
		}
	}

	inner.WriteString(children)
	return fmt.Sprintf("<%s%s%s>%s</%s>", cleanName, openAttrs, extraAttrs, inner.String(), cleanName)
}

// indexListEntryEnds locates the direct child elements named elementName in content (the inner XML
// of their parent) and returns, keyed by CompositeKey of their keyNames values, the byte offset just
// before each element's closing tag. Children can be merged into an entry by inserting them there.
//
// The entries are walked once with ForEach. Each one's Raw (its inner XML) is then found by scanning
// forward from the previous entry for its opening tag, so the whole index is built in a single pass.
// Entries that cannot be located are left out; callers then append a new element as before.
func indexListEntryEnds(content, elementName string, keyNames []string) map[string]int {
	ends := make(map[string]int)
	if content == "" || len(keyNames) == 0 {
		return ends
	}

	openTag := "<" + elementName
	cursor := 0
	GetFromXPath(xmldot.Get("<root>"+content+"</root>", "root"), elementName).ForEach(
		func(_ int, entry xmldot.Result) bool {
			values := make([]string, len(keyNames))
			for i, kn := range keyNames {
				if kn == "." {
					values[i] = entry.String()
				} else {
					values[i] = entry.Get(kn).String()
				}
			}

			for {
				idx := strings.Index(content[cursor:], openTag)
				if idx == -1 {
					// Not found: stop indexing, the remaining entries are treated as absent.
					return false
				}
				start := cursor + idx
				cursor = start + len(openTag)
				if cursor >= len(content) || !strings.ContainsRune("> \t\r\n", rune(content[cursor])) {
					// A longer element name sharing the prefix, e.g. <vlan-ids> for <vlan>.
					continue
				}
				gt := strings.IndexByte(content[cursor:], '>')
				if gt == -1 {
					return false
				}
				innerStart := cursor + gt + 1
				if content[innerStart-2] == '/' || !strings.HasPrefix(content[innerStart:], entry.Raw) {
					continue
				}
				end := innerStart + len(entry.Raw)
				if !strings.HasPrefix(content[end:], "</"+elementName+">") {
					continue
				}
				ends[CompositeKey(values...)] = end
				cursor = end
				return true
			}
		},
	)
	return ends
}

// CleanupRedundantRemoveOperations removes redundant operation="remove" attributes from child elements
// when a parent element already has operation="remove". This is called after the full NETCONF payload
// has been built to sanitize the XML before sending to the device.
//
// Example:
//
//	Input:  <trap operation="remove"><severity operation="remove"></severity></trap>
//	Output: <trap operation="remove"></trap>
//
// This prevents NETCONF errors like '"" is not a valid value' for empty child elements.
func CleanupRedundantRemoveOperations(body netconf.Body) netconf.Body {
	if body.Res() == "" {
		return body
	}

	// Start recursive cleanup from root level
	body = cleanupRedundantRemoveRecursive(body, "", make(map[string]bool))

	return body
}

// cleanupRedundantRemoveRecursive walks through the XML tree and removes redundant child operations.
// It processes the tree level by level, tracking which elements have operation="remove" to avoid
// checking the same elements multiple times.
func cleanupRedundantRemoveRecursive(body netconf.Body, basePath string, visited map[string]bool) netconf.Body {
	xml := body.Res()
	if xml == "" {
		return body
	}

	// Skip if we've already processed this path
	if visited[basePath] {
		return body
	}
	visited[basePath] = true

	// Get content at current path
	var currentResult xmldot.Result
	if basePath == "" {
		currentResult = xmldot.Get(xml, "")
	} else {
		currentResult = xmldot.Get(xml, basePath)
		if !currentResult.Exists() {
			return body
		}
	}

	// Find immediate child elements at this level by parsing Raw content
	// We need to find child element names, not search for operation="remove" yet
	rawXML := xml
	if basePath != "" {
		rawXML = currentResult.Raw
	}

	// Extract child element names from the raw XML
	childPattern := regexp.MustCompile(`<([a-zA-Z0-9\-_]+)[\s>]`)
	matches := childPattern.FindAllStringSubmatch(rawXML, -1)

	seen := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			elementName := match[1]
			if seen[elementName] {
				continue
			}
			seen[elementName] = true

			// Build path to this child element
			var childPath string
			if basePath == "" {
				childPath = elementName
			} else {
				childPath = basePath + "." + elementName
			}

			// Check if this child has operation="remove"
			operationPath := childPath + ".@operation"
			hasRemove := xmldot.Get(body.Res(), operationPath).String() == "remove"

			if hasRemove {
				// This element has operation="remove", clean up its children
				body = removeAllChildOperations(body, childPath)
			}

			// Recursively process this child's descendants
			body = cleanupRedundantRemoveRecursive(body, childPath, visited)
		}
	}

	return body
}

// removeAllChildOperations removes all child elements that have operation="remove" from under the given parent path.
// When a parent has operation="remove", all its children will be removed by the device anyway, so we delete
// child elements entirely to avoid redundant operations and prevent empty element errors.
// However, we preserve key elements (list identifiers) as they may be needed for identification.
func removeAllChildOperations(body netconf.Body, parentPath string) netconf.Body {
	xml := body.Res()

	parentResult := xmldot.Get(xml, parentPath)
	if !parentResult.Exists() {
		return body
	}

	rawXML := parentResult.Raw
	if rawXML == "" {
		return body
	}

	// Find all immediate child elements at this level
	childPattern := regexp.MustCompile(`<([a-zA-Z0-9\-_]+)[\s>]`)
	matches := childPattern.FindAllStringSubmatch(rawXML, -1)

	seen := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			childName := match[1]
			if seen[childName] {
				continue
			}
			seen[childName] = true

			childPath := parentPath + "." + childName

			// Check if this child exists and what it contains
			childResult := xmldot.Get(body.Res(), childPath)
			if !childResult.Exists() {
				continue
			}

			// Check if this child has operation="remove"
			operationPath := childPath + ".@operation"
			hasRemove := xmldot.Get(body.Res(), operationPath).String() == "remove"

			if hasRemove {
				// This child has operation="remove" under a parent that also has operation="remove"
				// Check if it contains keys - if so, keep it but remove the operation attribute
				// If it doesn't contain keys (empty or only has other operations), delete it entirely
				childContent := childResult.Raw

				if shouldDeleteEntireElement(childContent) || !containsKeys(childContent) {
					// No keys found, safe to delete entirely
					body = body.Delete(childPath)
				} else {
					// Has keys, just remove the operation attribute but keep the element
					body = body.Delete(operationPath)

					// Now recursively clean this element's children
					// Since the parent (host) has operation="remove", ALL descendants are redundant
					body = removeAllDescendantOperations(body, childPath)
				}
			} else {
				// Child doesn't have operation="remove", but we still need to check its descendants
				// because they might have redundant operation="remove" attributes
				body = removeAllDescendantOperations(body, childPath)
			}
		}
	}

	return body
}

// shouldDeleteEntireElement determines if an element should be deleted entirely or just have
// its operation attribute removed. Elements with only keys and operation="remove" should be
// deleted entirely to avoid empty elements like <severity operation="remove"></severity>.
func shouldDeleteEntireElement(content string) bool {
	if content == "" || strings.TrimSpace(content) == "" {
		return true
	}

	// Check if content only contains simple key elements (elements with text content only)
	// Pattern: <elementName>text</elementName>
	keyPattern := regexp.MustCompile(`^\s*(?:<[a-zA-Z0-9\-_]+>[^<]+</[a-zA-Z0-9\-_]+>\s*)+$`)
	return keyPattern.MatchString(content)
}

// containsKeys checks if the content contains key elements (simple elements with text content).
// Returns true if there are any key-like elements: <elementName>value</elementName>
func containsKeys(content string) bool {
	if content == "" || strings.TrimSpace(content) == "" {
		return false
	}

	// Pattern matches key elements: <elementName>text</elementName>
	keyPattern := regexp.MustCompile(`<[a-zA-Z0-9\-_]+>[^<]+</[a-zA-Z0-9\-_]+>`)
	return keyPattern.MatchString(content)
}

// removeAllDescendantOperations removes all operation="remove" attributes and elements from
// descendants of the given path. This is used when a parent has operation="remove" and we've
// decided to keep a child (because it has keys), but need to clean up all of that child's descendants.
func removeAllDescendantOperations(body netconf.Body, parentPath string) netconf.Body {
	xml := body.Res()

	parentResult := xmldot.Get(xml, parentPath)
	if !parentResult.Exists() {
		return body
	}

	rawXML := parentResult.Raw
	if rawXML == "" {
		return body
	}

	// Find all child elements at this level
	childPattern := regexp.MustCompile(`<([a-zA-Z0-9\-_]+)[\s>]`)
	matches := childPattern.FindAllStringSubmatch(rawXML, -1)

	seen := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			elementName := match[1]
			if seen[elementName] {
				continue
			}
			seen[elementName] = true

			childPath := parentPath + "." + elementName

			// Check if this child exists
			childResult := xmldot.Get(body.Res(), childPath)
			if !childResult.Exists() {
				continue
			}

			// Check if this child has operation="remove"
			operationPath := childPath + ".@operation"
			hasRemove := xmldot.Get(body.Res(), operationPath).String() == "remove"

			if hasRemove {
				// This descendant has operation="remove", delete it entirely
				// (we don't need to preserve it since the ancestor will be removed)
				body = body.Delete(childPath)
			} else {
				// No operation attribute, but recurse to check its children
				body = removeAllDescendantOperations(body, childPath)
			}
		}
	}

	return body
}

// SetFromXPath creates all elements in an XPath, including keys and namespaces,
// and optionally sets a value at the final path location.
// Supports single and composite keys:
//   - Single: /interface[name='GigabitEthernet1']
//   - Multiple predicates: /interface[name='GigabitEthernet1'][vrf='VRF1']
//   - Combined with 'and': /interface[name='GigabitEthernet1' and vrf='VRF1']
//   - Values with slashes: /interface[name='GigabitEthernet1/0/1']
//
// If value is nil or empty string, only the structure is created without setting a value.
// If value is non-empty, it's set at the final path location.
//
// Multi-Root Support:
// SetFromXPath properly handles multiple root-level sibling elements (e.g., both <deny> and <permit>
// at the same level). The underlying xmldot library automatically detects when different root paths
// are used and creates sibling elements instead of nesting them.
//
// Example (multi-root XML):
//
//	body := netconf.Body{}
//	body = SetFromXPath(body, "sequence", "10")
//	body = SetFromXPath(body, "deny/std-ace/prefix", "10.0.0.0")
//	body = SetFromXPath(body, "permit/std-ace/prefix", "192.168.0.0")
//	// Result: <sequence>10</sequence><deny>...</deny><permit>...</permit>
func SetFromXPath(body netconf.Body, xPath string, value any) netconf.Body {
	// Determine if we need to create empty structure
	// Only create empty structure if no value will be set
	hasValue := value != nil && value != ""
	ensureStructure := !hasValue

	body, pathSegments := buildXPathStructure(body, xPath, ensureStructure)

	// Only set the value if it's not nil and not empty string
	// This prevents overwriting key children when no value is needed
	if hasValue && len(pathSegments) > 0 {
		fullPath := strings.Join(pathSegments, ".")
		// Set the value using cleaned path
		body = body.Set(dotPath(fullPath), value)
		// Add namespace declarations using the original xPath converted to dot path format
		// augmentNamespaces expects dot-separated paths, not XPath with slashes
		dotXPath := strings.ReplaceAll(strings.TrimPrefix(xPath, "/"), "/", ".")
		body = augmentNamespaces(body, dotXPath)
	}

	return body
}

// AppendFromXPath creates all elements in an XPath and appends a value to a list by using
// the ".-1" syntax. This is useful for adding multiple items to a list without keys.
// The function automatically appends ".-1" to the final element in the path.
//
// Example:
//
//	body := netconf.Body{}
//	body = AppendFromXPath(body, "native/route-map/rule/match/ip/address", "10")
//	body = AppendFromXPath(body, "native/route-map/rule/match/ip/address", "20")
//	// Result: <native><route-map><rule><match><ip>
//	//           <address>10</address>
//	//           <address>20</address>
//	//         </ip></match></rule></route-map></native>
//
// Note: This function is designed for simple list items without keys. For lists with keys,
// use SetFromXPath with predicates instead.
func AppendFromXPath(body netconf.Body, xPath string, value any) netconf.Body {
	// Determine if we need to create empty structure
	hasValue := value != nil && value != ""
	ensureStructure := !hasValue

	body, pathSegments := buildXPathStructure(body, xPath, ensureStructure)

	// Append to the list using .-1 syntax
	if hasValue && len(pathSegments) > 0 {
		fullPath := strings.Join(pathSegments, ".") + ".-1"
		body = setWithNamespaces(body, fullPath, value)
	}

	// Augment namespaces for intermediate path elements using the original xPath
	// which preserves namespace prefixes (e.g. "Cisco-IOS-XE-bgp:bgp-route-map-set").
	// setWithNamespaces only receives cleaned pathSegments and cannot detect these.
	dotXPath := strings.ReplaceAll(strings.TrimPrefix(xPath, "/"), "/", ".")
	body = augmentNamespaces(body, dotXPath)

	return body
}

// AppendFromXPathMulti appends every value in values to the leaf-list at xPath. The result is
// the same as calling AppendFromXPath once per value, in order, but the values after the first
// are added with one read and one write of the body instead of one each, so a leaf-list of n
// values costs O(n) instead of O(n^2).
//
// The first value goes through AppendFromXPath, which creates the path, including keyed list
// entries and namespaces, and places the element as before. Each later AppendFromXPath call
// would append right after the last element with the leaf-list's name, which is the one just
// added, so the remaining values are formatted by xmldot and inserted there in one go. Empty
// strings, which AppendFromXPath treats as "create the path only", and leaf-lists with a
// namespace prefix or a predicate on the final segment fall back to one AppendFromXPath call
// per value.
func AppendFromXPathMulti[T string | int](body netconf.Body, xPath string, values []T) netconf.Body {
	appendEach := func(body netconf.Body, values []T) netconf.Body {
		for _, v := range values {
			body = AppendFromXPath(body, xPath, v)
		}
		return body
	}
	if len(values) < 2 {
		return appendEach(body, values)
	}
	for _, v := range values {
		if s, ok := any(v).(string); ok && s == "" {
			return appendEach(body, values)
		}
	}
	segments := splitXPathSegments(strings.TrimPrefix(xPath, "/"))
	if len(segments) == 0 {
		return appendEach(body, values)
	}
	finalElement, keys := parseXPathSegment(segments[len(segments)-1])
	if len(keys) > 0 || strings.Contains(finalElement, ":") {
		return appendEach(body, values)
	}

	body = AppendFromXPath(body, xPath, values[0])
	rest := values[1:]

	// The path exists now, so this only resolves it, including the index of a keyed list
	// entry that has siblings; it does not change the body.
	_, pathSegments := buildXPathStructure(body, xPath, false)
	if len(pathSegments) == 0 {
		return appendEach(body, rest)
	}
	leafName := pathSegments[len(pathSegments)-1]

	var fragments strings.Builder
	for _, v := range rest {
		fragments.WriteString(netconf.Body{}.Set(leafName, v).Res())
	}

	if len(pathSegments) == 1 {
		// Relative single-segment path (a nested list item's body): the leaf-list sits at the
		// root of a fragment that may hold other root elements.
		xml := body.Res()
		end := lastRootElementEnd(xml, leafName)
		if end == -1 {
			return appendEach(body, rest)
		}
		return netconf.NewBody(xml[:end] + fragments.String() + xml[end:])
	}

	parentPath := dotPath(strings.Join(pathSegments[:len(pathSegments)-1], "."))
	parentXML := xmldot.Get(body.Res(), parentPath).Raw
	end := lastRootElementEnd(parentXML, leafName)
	if end == -1 {
		return appendEach(body, rest)
	}
	return body.SetRaw(parentPath, parentXML[:end]+fragments.String()+parentXML[end:])
}

// lastRootElementEnd returns the index just past the close tag of the last root-level element
// named localName in xml, a fragment that may hold several root elements, or -1 if there is
// none or the fragment is not well formed.
func lastRootElementEnd(xml string, localName string) int {
	last := -1
	pos := 0
	for pos < len(xml) {
		lt := strings.IndexByte(xml[pos:], '<')
		if lt == -1 {
			break
		}
		lt += pos
		rest := xml[lt:]
		var skipTo string
		switch {
		case strings.HasPrefix(rest, "<!--"):
			skipTo = "-->"
		case strings.HasPrefix(rest, "<![CDATA["):
			skipTo = "]]>"
		case strings.HasPrefix(rest, "<?"), strings.HasPrefix(rest, "<!"):
			skipTo = ">"
		}
		if skipTo != "" {
			end := strings.Index(rest, skipTo)
			if end == -1 {
				return -1
			}
			pos = lt + end + len(skipTo)
			continue
		}
		gt := strings.IndexByte(rest, '>')
		if gt == -1 {
			return -1
		}
		tag := rest[1:gt]
		if strings.HasPrefix(tag, "/") {
			return -1
		}
		name := xmlLocalName(tag)
		end := lt + gt + 1
		if !strings.HasSuffix(tag, "/") {
			end = findElementEnd(xml, end, name)
			if end == -1 {
				return -1
			}
		}
		if name == localName {
			last = end
		}
		pos = end
	}
	return last
}

// xmlLocalName returns the element name of the tag text between "<" (or "</") and ">",
// without attributes, a trailing "/" or a namespace prefix.
func xmlLocalName(tag string) string {
	tag = strings.TrimSuffix(strings.TrimSpace(tag), "/")
	if idx := strings.IndexAny(tag, " \t\r\n"); idx != -1 {
		tag = tag[:idx]
	}
	if idx := strings.Index(tag, ":"); idx != -1 {
		tag = tag[idx+1:]
	}
	return tag
}

// findElementEnd returns the index just past the close tag of the element whose opening tag
// ends at start in xml, or -1 if the element is not closed. It counts nested elements with
// the same local name, so a list entry whose key leaf shares its name (for example
// <host-name><host-name>a</host-name><ip-list>...</ip-list></host-name>) is not cut short at
// the key leaf's close tag. Prefixed tags match by local name, self-closing tags do not
// change the depth, and comments, CDATA sections and processing instructions are skipped.
func findElementEnd(xml string, start int, localName string) int {
	depth := 1
	pos := start
	for pos < len(xml) {
		lt := strings.IndexByte(xml[pos:], '<')
		if lt == -1 {
			return -1
		}
		lt += pos
		rest := xml[lt:]
		switch {
		case strings.HasPrefix(rest, "<!--"):
			end := strings.Index(rest, "-->")
			if end == -1 {
				return -1
			}
			pos = lt + end + len("-->")
			continue
		case strings.HasPrefix(rest, "<![CDATA["):
			end := strings.Index(rest, "]]>")
			if end == -1 {
				return -1
			}
			pos = lt + end + len("]]>")
			continue
		case strings.HasPrefix(rest, "<?"), strings.HasPrefix(rest, "<!"):
			end := strings.IndexByte(rest, '>')
			if end == -1 {
				return -1
			}
			pos = lt + end + 1
			continue
		}
		gt := strings.IndexByte(rest, '>')
		if gt == -1 {
			return -1
		}
		tag := rest[1:gt]
		pos = lt + gt + 1
		if strings.HasPrefix(tag, "/") {
			if xmlLocalName(tag[1:]) == localName {
				depth--
				if depth == 0 {
					return pos
				}
			}
		} else if !strings.HasSuffix(tag, "/") && xmlLocalName(tag) == localName {
			depth++
		}
	}
	return -1
}

// extractAndReplaceElements parses root-level XML elements in order and replaces all instances
// of targetElementName with replacementXML, preserving all other elements.
// This is used when appending siblings with single-segment paths to preserve other root content.
func extractAndReplaceElements(xml, targetElementName, replacementXML string) string {
	if xml == "" {
		return replacementXML
	}

	var result strings.Builder
	remaining := strings.TrimSpace(xml)
	foundTarget := false

	for len(remaining) > 0 {
		remaining = strings.TrimSpace(remaining)
		if len(remaining) == 0 {
			break
		}

		// Must start with opening tag
		if !strings.HasPrefix(remaining, "<") {
			break
		}

		// Find the end of the opening tag
		endOfOpenTag := strings.Index(remaining, ">")
		if endOfOpenTag == -1 {
			break
		}

		// Extract element name from opening tag (handle attributes, namespaces, self-closing)
		openTag := remaining[1:endOfOpenTag]
		isSelfClosing := strings.HasSuffix(openTag, "/")
		if isSelfClosing {
			openTag = strings.TrimSuffix(openTag, "/")
		}

		// Extract element name (before space or attributes)
		elementName := strings.TrimSpace(openTag)
		if spaceIdx := strings.IndexAny(elementName, " \t\n"); spaceIdx != -1 {
			elementName = elementName[:spaceIdx]
		}

		// Remove namespace prefix if present
		if colonIdx := strings.Index(elementName, ":"); colonIdx != -1 {
			elementName = elementName[colonIdx+1:]
		}

		// Check if this is the target element
		if elementName == targetElementName {
			// Skip all instances of target element (we'll replace them all at once)
			if !foundTarget {
				result.WriteString(replacementXML)
				foundTarget = true
			}

			// Find and skip this target element
			if isSelfClosing {
				remaining = remaining[endOfOpenTag+1:]
			} else {
				elementEnd := findElementEnd(remaining, endOfOpenTag+1, elementName)
				if elementEnd == -1 {
					break
				}
				remaining = remaining[elementEnd:]
			}
		} else {
			// Keep this element as-is
			if isSelfClosing {
				fullElement := remaining[:endOfOpenTag+1]
				result.WriteString(fullElement)
				remaining = remaining[endOfOpenTag+1:]
			} else {
				elementEnd := findElementEnd(remaining, endOfOpenTag+1, elementName)
				if elementEnd == -1 {
					break
				}
				result.WriteString(remaining[:elementEnd])
				remaining = remaining[elementEnd:]
			}
		}
	}

	// If we never found the target element, append the replacement at the end
	if !foundTarget {
		result.WriteString(replacementXML)
	}

	return result.String()
}

// SetRawFromXPath creates all elements in an XPath, including keys and namespace declarations,
// then inserts raw XML content at the final path location. This is useful when you have
// pre-formatted XML that needs to be inserted as child elements.
//
// The value parameter should contain raw XML content (child elements, attributes, etc.) that will
// be parsed and inserted at the target path. The content is wrapped in the final element tag
// specified by the xPath.
//
// Multi-root Support:
// When called multiple times with the same path, this function appends the new XML content
// as an additional sibling element, creating a multi-root XML fragment at the parent level.
// The underlying xmldot library automatically handles multi-root fragments, making this safe for
// creating multiple sibling elements (e.g., multiple <interface> elements in a list).
//
// Example (single call):
//
//	xPath: /Cisco-IOS-XE-native:native/interface[name='Gi1']
//	value: "<description>Management</description><shutdown/>"
//	Result: <native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native">
//	          <interface>
//	            <name>Gi1</name>
//	            <description>Management</description>
//	            <shutdown/>
//	          </interface>
//	        </native>
//
// Example (multiple calls - multi-root):
//
//	First call:  SetRawFromXPath(body, "/native/interface", "<name>Gi1</name>")
//	Second call: SetRawFromXPath(body, "/native/interface", "<name>Gi2</name>")
//	Result: <native>
//	          <interface><name>Gi1</name></interface>
//	          <interface><name>Gi2</name></interface>
//	        </native>
//
// Unlike SetFromXPath, this function:
//   - Adds xmlns declarations for namespace prefixes in the path (via buildXPathStructure)
//   - Inserts the value as raw XML (parsed as child elements) rather than as text content
//   - Uses body.SetRaw() instead of body.Set() for XML insertion
//   - Supports appending multiple elements at the same path (multi-root fragments)
func SetRawFromXPath(body netconf.Body, xPath string, value string) netconf.Body {
	if len(value) == 0 {
		return body
	}

	// Remove leading slash if present
	xPath = strings.TrimPrefix(xPath, "/")

	// Split into segments while respecting bracket boundaries
	segments := splitXPathSegments(xPath)
	if len(segments) == 0 {
		return body
	}

	// Extract the final element name
	finalSegment := segments[len(segments)-1]
	finalElement, keys := parseXPathSegment(finalSegment)
	finalElementClean := removeNamespacePrefix(finalElement)

	// Build parent structure (everything except the final element)
	if len(segments) > 1 {
		// Multi-segment path: wrap the content with the final element tag
		wrappedContent := "<" + finalElementClean + ">" + value + "</" + finalElementClean + ">"
		parentXPath := "/" + strings.Join(segments[:len(segments)-1], "/")
		// Build structure but don't create empty elements (may already have content)
		body, _ = buildXPathStructure(body, parentXPath, false)

		// Get parent path for setting content
		parentPathSegments := make([]string, 0, len(segments)-1)
		for _, segment := range segments[:len(segments)-1] {
			elementName, _ := parseXPathSegment(segment)
			parentPathSegments = append(parentPathSegments, elementName)
		}
		parentPath := dotPath(strings.Join(parentPathSegments, "."))

		// Check if content already exists at parent path
		existingXML := xmldot.Get(body.Res(), parentPath).Raw

		if existingXML != "" {
			// Append wrapped element as sibling to existing content
			// xmldot now supports multi-root XML fragments at the parent level
			combinedXML := existingXML + wrappedContent
			body = body.SetRaw(parentPath, combinedXML)
		} else {
			// First element, set the wrapped content at parent
			body = body.SetRaw(parentPath, wrappedContent)
		}
	} else {
		// Single-segment path - SetRaw will wrap the content for us
		// Just prepare the inner content (with keys if present)
		innerContent := value
		if len(keys) > 0 {
			tempBody := netconf.Body{}
			for _, kv := range keys {
				tempBody = setWithNamespaces(tempBody, kv.Key, kv.Value)
			}
			innerContent = tempBody.Res() + value
		}

		// Check if multiple elements already exist at this path
		countPath := finalElementClean + ".#"
		count := xmldot.Get(body.Res(), countPath).Int()

		if count > 0 {
			// Elements already exist - need to append as sibling
			// Get the current XML body
			currentXML := body.Res()

			// Wrap the new content as a complete element
			wrappedNew := "<" + finalElementClean + ">" + innerContent + "</" + finalElementClean + ">"

			// Build reconstructed target elements (all existing + new)
			var reconstructedElements string
			for i := 0; i < int(count); i++ {
				elementPath := fmt.Sprintf("%s.%d", finalElementClean, i)
				elementContent := xmldot.Get(currentXML, elementPath).Raw
				reconstructedElements += "<" + finalElementClean + ">" + elementContent + "</" + finalElementClean + ">"
			}
			reconstructedElements += wrappedNew

			// Extract ALL root-level elements in order, replacing target element instances
			finalXML := extractAndReplaceElements(currentXML, finalElementClean, reconstructedElements)

			// Create a new body with all elements preserved
			body = netconf.NewBody(finalXML)
		} else {
			// First element at this path - SetRaw will wrap it
			body = body.SetRaw(finalElementClean, innerContent)
		}
	}

	// Add namespace declarations if present in the original path
	// Convert XPath segments back to dotPath format for augmentNamespaces
	if len(segments) > 0 {
		dotPathForNamespaces := strings.Join(segments, ".")
		body = augmentNamespaces(body, dotPathForNamespaces)
	}

	return body
}

// SetRawFromXPathMulti inserts multiple sibling elements at xPath in a single pass.
// It is equivalent to calling SetRawFromXPath once per entry in values, in order,
// but does so without re-parsing and rebuilding the body on every entry.
//
// SetRawFromXPath supports inserting repeated sibling elements (e.g. multiple
// <vlan> entries in a list) by being called once per item. Each call reads the
// current body, appends one more wrapped element, and rewrites the body - so
// building a list of n items costs n full body rebuilds, which is O(n^2) overall
// (confirmed by xmldot's own documented complexity for repeated Set operations
// against a growing document). This function performs the equivalent wrapping
// for every item up front (cheap: each wrap is independent of the others), then
// does exactly one existing-content read and one write, regardless of n.
//
// Only the multi-segment path form (xPath with a parent, e.g.
// ".../native/interface/description-list") is optimized here, since that is the
// form used by generated list-attribute code (data.getXPath() always yields at
// least one path segment). If a single-segment path is passed, this falls back
// to calling SetRawFromXPath in a loop so behavior still matches exactly.
func SetRawFromXPathMulti(body netconf.Body, xPath string, values []string) netconf.Body {
	// Drop empty values up front; SetRawFromXPath is a no-op for these.
	filtered := make([]string, 0, len(values))
	for _, v := range values {
		if len(v) > 0 {
			filtered = append(filtered, v)
		}
	}
	if len(filtered) == 0 {
		return body
	}
	if len(filtered) == 1 {
		return SetRawFromXPath(body, xPath, filtered[0])
	}

	trimmedPath := strings.TrimPrefix(xPath, "/")
	segments := splitXPathSegments(trimmedPath)
	if len(segments) <= 1 {
		// Rare/unused-by-generated-code shape: fall back to the safe,
		// already-correct (if quadratic) per-item behavior.
		for _, v := range filtered {
			body = SetRawFromXPath(body, xPath, v)
		}
		return body
	}

	finalSegment := segments[len(segments)-1]
	finalElement, _ := parseXPathSegment(finalSegment)
	finalElementClean := removeNamespacePrefix(finalElement)

	// Resolve the namespace for the final segment up front (if any), so it
	// can be embedded directly into each fragment below. Doing it this way -
	// baking xmlns into each fragment before the single combined write -
	// avoids needing any indexed Set() calls afterward. Each Set() by index
	// has to linear-scan to that index and rebuild the whole document, so
	// doing one per item (as an earlier version of this function did) is
	// itself an O(n) cost per item on top of the O(n) items - quadratic
	// overall, for work that embedding the attribute up front avoids
	// entirely.
	finalNamespace := ""
	if idx := strings.Index(finalSegment, ":"); idx != -1 {
		prefix := finalSegment[:idx]
		ns, ok := namespaceExceptions[prefix]
		if !ok {
			ns = namespaceBaseURL + prefix
		}
		finalNamespace = ns
	}

	// Wrap every item once - O(n) total, and independent per item.
	wrappedFragments := make([]string, 0, len(filtered))
	for _, v := range filtered {
		if finalNamespace != "" {
			wrappedFragments = append(wrappedFragments, "<"+finalElementClean+" xmlns=\""+finalNamespace+"\">"+v+"</"+finalElementClean+">")
		} else {
			wrappedFragments = append(wrappedFragments, "<"+finalElementClean+">"+v+"</"+finalElementClean+">")
		}
	}
	joinedContent := strings.Join(wrappedFragments, "")

	parentXPath := "/" + strings.Join(segments[:len(segments)-1], "/")
	body, _ = buildXPathStructure(body, parentXPath, false)

	parentPathSegments := make([]string, 0, len(segments)-1)
	for _, segment := range segments[:len(segments)-1] {
		elementName, _ := parseXPathSegment(segment)
		parentPathSegments = append(parentPathSegments, elementName)
	}
	parentPath := dotPath(strings.Join(parentPathSegments, "."))

	// Single read of existing content, single write of the combined result -
	// this is the part that used to happen once per item.
	existingXML := xmldot.Get(body.Res(), parentPath).Raw
	if existingXML != "" {
		body = body.SetRaw(parentPath, existingXML+joinedContent)
	} else {
		body = body.SetRaw(parentPath, joinedContent)
	}

	// Augment namespaces on the ancestor segments (containers like "native",
	// "spanning-tree") the normal way - these are always singleton elements,
	// so there's no array-size concern there. The final (list) segment's
	// namespace is already embedded in each fragment above, so it needs no
	// further handling here.
	if len(segments) > 1 {
		ancestorDotPath := strings.Join(segments[:len(segments)-1], ".")
		body = augmentNamespaces(body, ancestorDotPath)
	}

	return body
}

// GetFromXPath converts an XPath expression to a xmldot path and retrieves the result.
// Uses manual filtering to correctly handle both single and multiple elements with predicates.
// Supports the same XPath formats as SetFromXPath:
//   - Single: /interface[name='GigabitEthernet1']
//   - Multiple predicates: /interface[name='GigabitEthernet1'][vrf='VRF1']
//   - Combined with 'and': /interface[name='GigabitEthernet1' and vrf='VRF1']
//   - Values with slashes: /interface[name='GigabitEthernet1/0/1']
//   - Nested paths: /native/interface[name='Gi1']/ip/address
//
// Example: /native/interface[name='Gi1']/ip/address
// Processes path segments, validates predicates, and constructs the final xmldot path
func GetFromXPath(res xmldot.Result, xPath string) xmldot.Result {
	// Remove leading slash if present
	xPath = strings.TrimPrefix(xPath, "/")

	// Split into segments while respecting bracket boundaries
	segments := splitXPathSegments(xPath)

	// Use manual filtering to handle both single and multiple elements with predicates.
	// Work with the Result directly to properly handle both absolute and relative paths.
	current := res
	pathSoFar := make([]string, 0, len(segments))

	for _, segment := range segments {
		elementName, keys := parseXPathSegment(segment)

		// Remove namespace prefix from element name
		elementName = removeNamespacePrefix(elementName)
		pathSoFar = append(pathSoFar, elementName)

		// Build current path
		currentPath := strings.Join(pathSoFar, ".")

		// Check if there are multiple sibling elements
		countPath := currentPath + ".#"
		var count int64
		if len(pathSoFar) == 1 {
			// For single-segment paths, check count on the current result directly
			count = current.Get(elementName + ".#").Int()
		} else {
			// For multi-segment paths, check from the original result
			count = res.Get(countPath).Int()
		}

		// Apply filtering if keys exist
		if len(keys) > 0 {
			found := false
			if count > 1 {
				// Multiple elements - iterate using numeric indices
				for idx := 0; idx < int(count); idx++ {
					var item xmldot.Result
					if len(pathSoFar) == 1 {
						item = current.Get(fmt.Sprintf("%s.%d", elementName, idx))
					} else {
						indexedPath := fmt.Sprintf("%s.%d", currentPath, idx)
						item = res.Get(indexedPath)
					}

					allMatch := true
					for _, kv := range keys {
						// Remove namespace prefix from key name
						keyName := removeNamespacePrefix(kv.Key)
						keyResult := item.Get(keyName)
						if !keyResult.Exists() || keyResult.String() != kv.Value {
							allMatch = false
							break
						}
					}

					if allMatch {
						// Update currentPath to point to the matched item
						pathSoFar[len(pathSoFar)-1] = fmt.Sprintf("%s.%d", elementName, idx)
						current = item
						found = true
						break
					}
				}
			} else {
				// Single element - check directly
				var currentResult xmldot.Result
				if len(pathSoFar) == 1 {
					currentResult = current.Get(elementName)
				} else {
					currentResult = res.Get(currentPath)
				}

				allMatch := true
				for _, kv := range keys {
					// Remove namespace prefix from key name
					keyName := removeNamespacePrefix(kv.Key)
					keyResult := currentResult.Get(keyName)
					if !keyResult.Exists() || keyResult.String() != kv.Value {
						allMatch = false
						break
					}
				}
				found = allMatch
				if found {
					current = currentResult
				}
			}

			if !found {
				return xmldot.Result{}
			}
		} else {
			// No keys - navigate to the element using current (which may be
			// an indexed result from predicate matching like extended.0)
			current = current.Get(elementName)
		}
	}

	// Return the final result
	// We need to check if the final element has siblings (is part of an array)
	// Since current is already pointing to the (first) element, we need to
	// check the parent for the count of this element type

	// Get the element name of the last segment (without any numeric index)
	lastElementName := pathSoFar[len(pathSoFar)-1]
	if dotIdx := strings.LastIndex(lastElementName, "."); dotIdx >= 0 {
		if _, err := fmt.Sscanf(lastElementName[dotIdx+1:], "%d", new(int)); err == nil {
			lastElementName = lastElementName[:dotIdx]
		}
	}

	// To check for siblings, we need the parent result
	// Build parent path from all segments except the last
	var parentResult xmldot.Result
	if len(pathSoFar) == 1 {
		parentResult = res
	} else {
		parentPath := strings.Join(pathSoFar[:len(pathSoFar)-1], ".")
		parentResult = res.Get(parentPath)
	}

	// Check count of elements with this name under the parent
	count := parentResult.Get(lastElementName + ".#").Int()
	if count > 1 {
		// Multiple elements - return array result using #. syntax
		return parentResult.Get("#." + lastElementName)
	}

	// Single element or no element found
	return current
}

// ListXPathKeys enumerates the list entries named elementName below parentXPath and returns their
// key values, one []string per entry in document order, with the values ordered as in keyNames.
//
// It is used by bulk resources to discover which items exist on a device, for example when a
// resource is imported and the full configuration below the parent container has to be read.
// Entries that do not carry all requested keys are skipped, as they cannot be addressed.
//
// Example:
//
//	res:          <data><native><interface>
//	                <GigabitEthernet><name>1</name></GigabitEthernet>
//	                <GigabitEthernet><name>2</name></GigabitEthernet>
//	                <Loopback><name>1</name></Loopback>
//	              </interface></native></data>
//	parentXPath:  "data/Cisco-IOS-XE-native:native/interface"
//	elementName:  "GigabitEthernet"
//	keyNames:     []string{"name"}
//	Returns:      [][]string{{"1"}, {"2"}}
func ListXPathKeys(res xmldot.Result, parentXPath, elementName string, keyNames []string) [][]string {
	parent := GetFromXPath(res, parentXPath)
	if !parent.Exists() {
		return nil
	}

	name := removeNamespacePrefix(elementName)

	// Walk the siblings in a single ForEach pass. Addressing them one by one by numeric index
	// rescans the list for every entry, which is quadratic in the list length.
	keys := [][]string{}
	GetFromXPath(parent, name).ForEach(func(_ int, entry xmldot.Result) bool {
		values := make([]string, 0, len(keyNames))
		for _, keyName := range keyNames {
			value := entry.Get(removeNamespacePrefix(keyName))
			if !value.Exists() {
				return true
			}
			values = append(values, value.String())
		}
		keys = append(keys, values)
		return true
	})
	return keys
}

// CompositeKey joins one or more key values into a single string suitable
// for use as a map key (see CollectListItemsXML), using a separator
// character unlikely to appear in real configuration values.
func CompositeKey(values ...string) string {
	return strings.Join(values, "\x1f")
}

// CollectListItemsXML walks the entries of list (a GetFromXPath result for
// the list itself, either one element or an array of them) exactly once and
// returns them keyed by CompositeKey of their key value(s).
//
// Generated read code used to look up each declared item with its own
// GetFromXPath(...).ForEach scan over the whole list, which is quadratic in
// the list length. Collecting the list once and reusing the result via O(1)
// map lookups keeps the total cost to a single pass.
//
// Pass the list's full XPath to GetFromXPath, for example
// "data/native/interface/Loopback[name=201]/ipv6/address/prefix-list", not the
// parent's: in a reply that holds several instances of the parent, as bulk
// resources read, GetFromXPath on the keyed parent alone returns an array of
// every sibling, whose Raw is empty.
//
// This relies on xmldot v0.6.0 or later. Earlier versions capped array
// queries at 1000 elements, so every item past the 1000th was silently
// dropped (#619).
func CollectListItemsXML(list xmldot.Result, keyNames []string) map[string]xmldot.Result {
	return CollectListItemsXMLNormalized(list, keyNames, nil)
}

// CollectListItemsXMLNormalized is CollectListItemsXML for lists whose keys
// have a normalize option. normalize holds one function per key name (nil for
// a key that is compared as is), and each key value is normalized before it
// becomes part of the map key, so a device value in another form (for example
// another case) still matches. Look items up with NormalizedCompositeKey and
// the same normalize slice.
func CollectListItemsXMLNormalized(list xmldot.Result, keyNames []string, normalize []func(string) string) map[string]xmldot.Result {
	result := make(map[string]xmldot.Result)
	list.ForEach(func(_ int, match xmldot.Result) bool {
		keyParts := make([]string, len(keyNames))
		for i, kn := range keyNames {
			keyParts[i] = match.Get(removeNamespacePrefix(kn)).String()
		}
		result[NormalizedCompositeKey(normalize, keyParts...)] = match
		return true
	})
	return result
}

// NormalizedCompositeKey is CompositeKey after applying normalize[i], when it
// is set, to values[i].
func NormalizedCompositeKey(normalize []func(string) string, values ...string) string {
	if len(normalize) == 0 {
		return CompositeKey(values...)
	}
	parts := make([]string, len(values))
	for i, v := range values {
		if i < len(normalize) && normalize[i] != nil {
			v = normalize[i](v)
		}
		parts[i] = v
	}
	return CompositeKey(parts...)
}

// IsListPath checks if an XPath represents a list item (ends with a predicate).
// List items have predicates like [name='value'] or [name=value] at the end of their XPath,
// while containers/singletons don't end with predicates.
//
// This is useful for determining if an empty GetConfig response should be
// interpreted as "resource not found" (for list items) vs other semantics.
//
// Parameters:
//   - xPath: The XPath to check
//
// Returns:
//   - true if the path ends with a predicate (is a list item)
//   - false if the path does not end with a predicate (is a container/singleton)
//
// Examples:
//   - "/native/interface/Vlan[name=10]" → true (ends with predicate)
//   - "/native/interface/GigabitEthernet[name='1/0/1']" → true (ends with predicate)
//   - "/native/router/bgp[id=65000]/neighbor" → false (has predicate but doesn't end with one)
//   - "/native/clock" → false (container)
//   - "/native/hostname" → false (singleton)
func IsListPath(xPath string) bool {
	// Trim whitespace
	xPath = strings.TrimSpace(xPath)

	// Check if the path ends with a closing bracket (predicate)
	// A list path will end with something like [name='value']
	return strings.HasSuffix(xPath, "]")
}

// TrimNetconfTrailingWhitespace trims trailing whitespace from each line in a string
// and removes trailing empty lines from the end of the string.
// This is used to normalize multi-line string values returned by NETCONF, which may
// have trailing spaces that differ from the original configuration.
//
// IOS-XE NETCONF responses often include trailing whitespace on each line of multi-line
// strings (like banners), causing Terraform to detect false drift when comparing the
// configured value with the value read from the device.
//
// Additionally, YAML block scalars (using |) include a trailing newline by default,
// while NETCONF responses may not. This function normalizes both by removing trailing
// empty lines after trimming each line.
//
// This function processes the string line by line, trimming trailing whitespace from
// each line while preserving leading whitespace and the overall structure.
//
// Parameters:
//   - s: The string to process
//
// Returns:
//   - The string with trailing whitespace removed from each line and trailing empty lines removed
//
// Example:
//
//	input:  "Line 1   \nLine 2\t\nLine 3  \n"
//	output: "Line 1\nLine 2\nLine 3"
func TrimNetconfTrailingWhitespace(s string) string {
	if s == "" {
		return s
	}

	lines := strings.Split(s, "\n")
	for i, line := range lines {
		// IOS-XE strips both leading and trailing whitespace from banner text on the round-trip
		lines[i] = strings.TrimRight(line, " \t\r")
		lines[i] = strings.TrimLeft(lines[i], " \t")
	}

	// Remove leading empty lines
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}

	// Remove trailing empty lines
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return strings.Join(lines, "\n")
}

// IsGetConfigResponseEmpty checks if a GetConfig response has an empty <data> element.
// Returns true if the response contains <data></data> with no child elements,
// indicating that the requested configuration does not exist on the device.
//
// This is useful for determining if a resource exists before attempting to parse
// its attributes, particularly during Read operations or import.
//
// IMPORTANT: This should typically be combined with IsListPath() to only treat
// empty responses as "not found" for list items:
//
//	if helpers.IsGetConfigResponseEmpty(&res) && helpers.IsListPath(state.getXPath()) {
//	    // List item does not exist
//	    resp.State.RemoveResource(ctx)
//	    return
//	}
//
// Parameters:
//   - res: The NETCONF response from GetConfig operation
//
// Returns:
//   - true if the data element is empty (no child elements)
//   - false if the data element contains configuration
//
// Example usage:
//
//	res, err := device.NetconfClient.GetConfig(ctx, "running", filter)
//	if err != nil {
//	    return err
//	}
//	if helpers.IsGetConfigResponseEmpty(&res) && helpers.IsListPath(state.getXPath()) {
//	    // Resource does not exist (list item)
//	    resp.State.RemoveResource(ctx)
//	    return
//	}
//	// Parse the configuration
//	state.fromBodyXML(ctx, res.Res)
func IsGetConfigResponseEmpty(res *netconf.Res) bool {
	if res == nil {
		return true
	}

	// Get the data element from the response
	dataResult := res.Res.Get("data")

	// If data element doesn't exist, consider it empty
	if !dataResult.Exists() {
		return true
	}

	// Check if data element has any children using Map()
	// An empty <data></data> element will have an empty map
	children := dataResult.Map()

	// If the map is empty (no child elements), the response is empty
	// The "%" key represents direct text content, which we also want to ignore
	// since whitespace-only content is not meaningful configuration
	for key := range children {
		if key != "%" {
			return false
		}
	}

	return true
}
