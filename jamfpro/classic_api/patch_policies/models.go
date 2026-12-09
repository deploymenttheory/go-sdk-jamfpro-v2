package patch_policies

import "encoding/xml"

// RequestPatchPolicy is the body for creating and updating a patch policy.
type RequestPatchPolicy struct {
	XMLName                      xml.Name        `xml:"patch_policy"`
	General                      General         `xml:"general"`
	Scope                        Scope           `xml:"scope"`
	UserInteraction              UserInteraction `xml:"user_interaction"`
	SoftwareTitleConfigurationID int             `xml:"software_title_configuration_id,omitempty"`
}

// General holds the general settings of a patch policy.
type General struct {
	Name               string `xml:"name"`
	Enabled            bool   `xml:"enabled"`
	TargetVersion      string `xml:"target_version"`
	DistributionMethod string `xml:"distribution_method"`
	AllowDowngrade     bool   `xml:"allow_downgrade"`
	PatchUnknown       bool   `xml:"patch_unknown"`
}

// Scope holds the scope of a patch policy.
type Scope struct {
	AllComputers bool `xml:"all_computers"`
}

// UserInteraction holds the Self Service and notification settings of a patch policy.
type UserInteraction struct {
	InstallButtonText      string         `xml:"install_button_text,omitempty"`
	SelfServiceDescription string         `xml:"self_service_description,omitempty"`
	Notifications          *Notifications `xml:"notifications,omitempty"`
	Deadlines              *Deadlines     `xml:"deadlines,omitempty"`
	GracePeriod            *GracePeriod   `xml:"grace_period,omitempty"`
}

// Notifications holds the notification settings of a patch policy.
type Notifications struct {
	Enabled   bool      `xml:"notification_enabled"`
	Type      string    `xml:"notification_type,omitempty"`
	Subject   string    `xml:"notification_subject,omitempty"`
	Message   string    `xml:"notification_message,omitempty"`
	Reminders Reminders `xml:"reminders"`
}

// Reminders holds the reminder settings of a patch policy notification.
type Reminders struct {
	Enabled   bool `xml:"notification_reminders_enabled"`
	Frequency int  `xml:"notification_reminder_frequency,omitempty"`
}

// Deadlines holds the deadline settings of a patch policy.
type Deadlines struct {
	Enabled bool `xml:"deadline_enabled"`
	Period  int  `xml:"deadline_period,omitempty"`
}

// GracePeriod holds the grace period settings of a patch policy.
type GracePeriod struct {
	Duration            int    `xml:"grace_period_duration,omitempty"`
	NotificationSubject string `xml:"notification_center_subject,omitempty"`
	Message             string `xml:"message,omitempty"`
}

// CreateUpdateResponse is the response for create and update, holding the patch policy ID.
type CreateUpdateResponse struct {
	XMLName xml.Name `xml:"patch_policy"`
	ID      int      `xml:"id"`
}
