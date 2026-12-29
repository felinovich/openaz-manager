// SPDX-License-Identifier: GPL-3.0-only

package models

import "time"

type UIEnvironment struct {
	Mode           string `json:"mode"`
	State          string `json:"state"`
	Account        string `json:"account,omitempty"`
	Subscription   string `json:"subscription,omitempty"`
	SubscriptionID string `json:"subscriptionId,omitempty"`
	Tenant         string `json:"tenant,omitempty"`
	AZVersion      string `json:"azVersion,omitempty"`
	Message        string `json:"message"`
}

type UIAzureOptions struct {
	Accounts               []Cuenta      `json:"accounts"`
	Subscriptions          []Suscripcion `json:"subscriptions"`
	SelectedAccount        string        `json:"selectedAccount,omitempty"`
	SelectedTenant         string        `json:"selectedTenant,omitempty"`
	SelectedSubscriptionID string        `json:"selectedSubscriptionId,omitempty"`
}

type UIResourceContext struct {
	Account        string `json:"account"`
	Tenant         string `json:"tenant"`
	Subscription   string `json:"subscription"`
	SubscriptionID string `json:"subscriptionId"`
	ResourceGroup  string `json:"resourceGroup"`
	ResourceID     string `json:"resourceId"`
	ResourceType   string `json:"resourceType"`
	ResourceKind   string `json:"resourceKind,omitempty"`
	Environment    string `json:"environment"`
}

type UIResource struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Type           string            `json:"type"`
	Family         string            `json:"family"`
	Location       string            `json:"location"`
	ResourceGroup  string            `json:"resourceGroup"`
	Subscription   string            `json:"subscription"`
	SubscriptionID string            `json:"subscriptionId"`
	Account        string            `json:"account"`
	Tenant         string            `json:"tenant"`
	State          string            `json:"state"`
	Environment    string            `json:"environment"`
	URL            string            `json:"url,omitempty"`
	Plan           string            `json:"plan,omitempty"`
	Runtime        string            `json:"runtime,omitempty"`
	Tags           map[string]string `json:"tags"`
}

type UIInventory struct {
	Resources []UIResource `json:"resources"`
	Warnings  []Problema   `json:"warnings"`
}

func (r UIResource) Context() UIResourceContext {
	return UIResourceContext{
		Account: r.Account, Tenant: r.Tenant, Subscription: r.Subscription,
		SubscriptionID: r.SubscriptionID, ResourceGroup: r.ResourceGroup,
		ResourceID: r.ID, ResourceType: r.Type, ResourceKind: r.Runtime,
		Environment: r.Environment,
	}
}

func (c UIResourceContext) Azure() ContextoAzure {
	return ContextoAzure{
		CuentaID: c.Account, TenantID: c.Tenant, SuscripcionID: c.SubscriptionID,
		Grupo: c.ResourceGroup, RecursoID: c.ResourceID,
		TipoRecurso: c.ResourceType, KindRecurso: c.ResourceKind, Entorno: c.Environment,
	}
}

type UIFileListRequest struct {
	Context UIResourceContext `json:"context"`
	Side    string            `json:"side"`
	Path    string            `json:"path"`
}

type UIFileEntry struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Path     string `json:"path"`
	ETag     string `json:"etag,omitempty"`
	Size     int64  `json:"size,omitempty"`
	Modified string `json:"modified"`
	Icon     string `json:"icon,omitempty"`
}

type UIAppSetting struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Secret      bool   `json:"secret"`
	SlotSetting bool   `json:"slotSetting,omitempty"`
}

type UISettingsUpdate struct {
	Context          UIResourceContext `json:"context"`
	Changes          map[string]string `json:"changes"`
	Deleted          []string          `json:"deleted,omitempty"`
	SlotSettings     map[string]bool   `json:"slotSettings,omitempty"`
	ProductionPhrase string            `json:"productionPhrase,omitempty"`
}

type UIOperationRequest struct {
	Kind    string            `json:"kind"`
	Context UIResourceContext `json:"context"`
	Payload map[string]any    `json:"payload,omitempty"`
}

type UIPublicationRequest struct {
	Context          UIResourceContext `json:"context"`
	Profile          string            `json:"profile"`
	ProfileID        string            `json:"profileId,omitempty"`
	ProjectPath      string            `json:"projectPath"`
	Language         string            `json:"language"`
	Target           string            `json:"target"`
	Family           string            `json:"family,omitempty"`
	BuildCommand     string            `json:"buildCommand"`
	Verify           bool              `json:"verify"`
	VerificationPath string            `json:"verificationPath"`
	Slot             string            `json:"slot,omitempty"`
	ExpectedResponse string            `json:"expectedResponse,omitempty"`
	ProductionPhrase string            `json:"productionPhrase,omitempty"`
	BuildFingerprint string            `json:"buildFingerprint,omitempty"`
	BuildReviewed    bool              `json:"buildReviewed,omitempty"`
}

type UIOperationEvent struct {
	Time    string `json:"time"`
	Message string `json:"message"`
	Level   string `json:"level"`
}

type UIOperation struct {
	ID          string             `json:"id"`
	Kind        string             `json:"kind"`
	Target      string             `json:"target"`
	State       string             `json:"state"`
	Progress    *float64           `json:"progress,omitempty"`
	CurrentStep int                `json:"currentStep"`
	Message     string             `json:"message"`
	Events      []UIOperationEvent `json:"events"`
	StartedAt   time.Time          `json:"startedAt"`
	Bytes       int64              `json:"bytes,omitempty"`
	TotalBytes  int64              `json:"totalBytes,omitempty"`
	Resource    *UIResource        `json:"resource,omitempty"`
	Problem     *Problema          `json:"problem,omitempty"`
}

type UILogEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type UIMetricsRequest struct {
	Context UIResourceContext `json:"context"`
	Metric  string            `json:"metric"`
	Range   string            `json:"range"`
}

type UIMetricPoint struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

type UIMetricSeries struct {
	Unit      string          `json:"unit"`
	Points    []UIMetricPoint `json:"points"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type UICostGroup struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

type UICostSummary struct {
	Currency         string        `json:"currency"`
	Current          *float64      `json:"current"`
	Previous         *float64      `json:"previous"`
	Forecast         *float64      `json:"forecast"`
	UpdatedAt        time.Time     `json:"updatedAt"`
	PermissionDenied bool          `json:"permissionDenied,omitempty"`
	Groups           []UICostGroup `json:"groups"`
}

type UIQueryRequest struct {
	Context UIResourceContext `json:"context"`
	Query   string            `json:"query"`
}

type UIQueryResult struct {
	Command string `json:"command"`
	Output  string `json:"output"`
}
