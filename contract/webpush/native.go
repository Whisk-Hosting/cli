package webpush

import (
	"regexp"
	"slices"
	"strings"

	"github.com/whisk-run/contract/apitypes"
)

// Phone and desktop apps get the same notifications as browsers (CONTRACT.md §8): an Apple app's
// device through Apple's push service (APNs) and an Android app's through Firebase Cloud
// Messaging (FCM), each with the business's own key, which Whisk reads from the app's secrets.

// The services a phone or desktop app's device is reached through, as a device lists them.
const (
	ServiceAPNs = "apns"
	ServiceFCM  = "fcm"
)

// The secrets that hold the business's own keys. APNs takes a token signing key (.p8) made in
// the Apple Developer account, its key id and the team id; FCM takes a Firebase service account's
// JSON key.
const (
	SecretAPNsKey    = "APNS_KEY"
	SecretAPNsKeyID  = "APNS_KEY_ID"
	SecretAPNsTeamID = "APNS_TEAM_ID"
	SecretFCMAccount = "FCM_SERVICE_ACCOUNT"
)

// Secrets is the secrets a service needs set before a device of it is taken.
func Secrets(service string) []string {
	switch service {
	case ServiceAPNs:
		return []string{SecretAPNsKey, SecretAPNsKeyID, SecretAPNsTeamID}
	case ServiceFCM:
		return []string{SecretFCMAccount}
	}
	return nil
}

// NativeDevice is a phone or desktop app's device, checked.
type NativeDevice struct {
	Service string
	Token   string
	// Topic is an Apple app's bundle id and Sandbox whether its token is from a build Xcode
	// installed; neither is set for FCM.
	Topic   string
	Sandbox bool
}

// Endpoint is the key a device is kept under, unique among an app's devices: the service and the
// token, which no browser's https endpoint can be.
func (d NativeDevice) Endpoint() string { return d.Service + ":" + d.Token }

var (
	apnsToken  = regexp.MustCompile(`^[0-9a-f]+$`)
	bundleID   = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
	fcmToken   = regexp.MustCompile(`^[A-Za-z0-9_:.-]+$`)
	nativeFix  = "Send exactly one of subscription (a browser's), apns {token, topic, environment} (an Apple app's) or fcm {token} (an Android app's)."
	tokenWords = "Send the device token the app was given"
)

// Device reads which kind of device a request names: a browser's subscription (native false) or
// a phone or desktop app's, checked.
func Device(in apitypes.AddPushDeviceRequest) (NativeDevice, bool, *Problem) {
	browser := in.Subscription.Endpoint != "" || in.Subscription.Keys.P256DH != "" || in.Subscription.Keys.Auth != ""
	named := len(slices.Collect(func(yield func(bool) bool) {
		for _, b := range []bool{browser, in.APNs != nil, in.FCM != nil} {
			if b && !yield(b) {
				return
			}
		}
	}))
	switch {
	case named > 1:
		return NativeDevice{}, false, &Problem{Code: "PUSH_SUBSCRIPTION_INVALID", Message: "The request names more than one device.", Fix: nativeFix}
	case in.APNs != nil:
		d, p := checkAPNs(*in.APNs)
		return d, true, p
	case in.FCM != nil:
		d, p := checkFCM(*in.FCM)
		return d, true, p
	}
	return NativeDevice{}, false, nil
}

func checkAPNs(a apitypes.APNsDevice) (NativeDevice, *Problem) {
	bad := func(message, fix string) (NativeDevice, *Problem) {
		return NativeDevice{}, &Problem{Code: "PUSH_SUBSCRIPTION_INVALID", Message: message, Fix: fix}
	}
	token := strings.ToLower(strings.TrimSpace(a.Token))
	if len(token) < 64 || len(token) > 200 || len(token)%2 != 0 || !apnsToken.MatchString(token) {
		return bad("The APNs device token is not hex.", tokenWords+" in didRegisterForRemoteNotificationsWithDeviceToken as hex, each byte two characters.")
	}
	if !bundleID.MatchString(a.Topic) || len(a.Topic) > 155 {
		return bad("The APNs topic is not a bundle id.", "Send the app's bundle id as topic, such as com.example.jobs.")
	}
	switch a.Environment {
	case "", "production":
		return NativeDevice{Service: ServiceAPNs, Token: token, Topic: a.Topic}, nil
	case "sandbox":
		return NativeDevice{Service: ServiceAPNs, Token: token, Topic: a.Topic, Sandbox: true}, nil
	}
	return bad("The APNs environment is neither production nor sandbox.", "Send production for the App Store and TestFlight, sandbox for a build Xcode installed.")
}

func checkFCM(f apitypes.FCMDevice) (NativeDevice, *Problem) {
	token := strings.TrimSpace(f.Token)
	if len(token) < 100 || len(token) > 4096 || !fcmToken.MatchString(token) {
		return NativeDevice{}, &Problem{Code: "PUSH_SUBSCRIPTION_INVALID", Message: "The FCM registration token is not one.",
			Fix: tokenWords + " by FirebaseMessaging.getInstance().getToken(), as it is."}
	}
	return NativeDevice{Service: ServiceFCM, Token: token}, nil
}

// KeysMissing is the problem of a device whose service's keys the app has not set: names are the
// secrets missing.
func KeysMissing(service string, names []string) *Problem {
	which := map[bool]string{true: "Firebase Cloud Messaging", false: "Apple's push service"}[service == ServiceFCM]
	return &Problem{Code: "PUSH_KEYS_MISSING", Message: "The app has no key for " + which + ", so its notifications cannot be sent to this device.",
		Fix:     "Declare " + strings.Join(names, ", ") + " under secrets in whisk.yaml, deploy, and ask an owner to set them on the app's secrets page; then register the device again.",
		Details: map[string]any{"service": service, "names": names}}
}
