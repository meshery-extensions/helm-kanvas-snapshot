package errors

import (
	"fmt"

	"github.com/layer5io/meshkit/errors"
)

var (
	ErrInvalidChartURICode          = "kanvas-snapshot-900"
	ErrCreatingMesheryDesignCode    = "kanvas-snapshot-901"
	ErrGeneratingSnapshotCode       = "kanvas-snapshot-902"
	ErrHTTPPostRequestCode          = "kanvas-snapshot-903"
	ErrDecodingAPICode              = "kanvas-snapshot-905"
	ErrUnexpectedResponseCodeCode   = "kanvas-snapshot-906"
	ErrRequiredFieldNotProvidedCode = "kanvas-snapshot-907"
	ErrInvalidEmailFormatCode       = "kanvas-snapshot-908"
	ErrGitHubAuthCode               = "kanvas-snapshot-909"
	ErrGitHubDispatchFailedCode     = "kanvas-snapshot-910"
)

func ErrInvalidChartURI(err error) error {
	return errors.New(ErrInvalidChartURICode, errors.Alert,
		[]string{"Invalid or missing Helm chart URI."},
		[]string{err.Error()},
		[]string{"The provided URI for the Helm chart is either missing or invalid."},
		[]string{"Ensure the Helm chart URI is correctly provided."},
	)
}

func ErrCreatingMesheryDesign(err error) error {
	return errors.New(ErrCreatingMesheryDesignCode, errors.Alert,
		[]string{"Failed to create Meshery design."},
		[]string{fmt.Sprintf("Error: Ensure the Helm chart URI is correct. %s", err.Error())},
		[]string{"Meshery Design creation failed due to an error."},
		[]string{"Check Meshery API connection and ensure the payload is correct."},
	)
}

func ErrGeneratingSnapshot(err error) error {
	return errors.New(ErrGeneratingSnapshotCode, errors.Alert,
		[]string{"Failed to generate snapshot."},
		[]string{err.Error()},
		[]string{"Snapshot generation failed due to an error."},
		[]string{"Check that the GitHub workflow access token is valid and that the snapshot workflow dispatch payload is correct."},
	)
}

func ErrHTTPPostRequest(err error) error {
	return errors.New(ErrHTTPPostRequestCode, errors.Alert,
		[]string{"Failed to perform HTTP POST request."},
		[]string{err.Error()},
		[]string{"HTTP POST request failed while communicating with the Meshery API."},
		[]string{"Check network connectivity, Meshery API availability, request parameters, and authentication credentials."},
	)
}

func ErrDecodingAPI(err error) error {
	return errors.New(ErrDecodingAPICode, errors.Alert,
		[]string{"Failed to decode API response."},
		[]string{err.Error()},
		[]string{"API response could not be decoded into the expected format."},
		[]string{"Ensure the Meshery API response format is correct."},
	)
}

func ErrUnexpectedResponseCode(statusCode int, body string) error {
	return errors.New(ErrUnexpectedResponseCodeCode, errors.Alert,
		[]string{"Received unexpected response code from Meshery API."},
		[]string{fmt.Sprintf("Status Code: %d, Body: %s", statusCode, body)},
		[]string{"The API returned an unexpected status code."},
		[]string{"Check the request details and ensure the Meshery API is functioning correctly."},
	)
}

func ErrRequiredFieldNotProvided(err error, field string) error {
	return errors.New(ErrRequiredFieldNotProvidedCode, errors.Alert,
		[]string{"All required flags are not passed."},
		[]string{err.Error()},
		[]string{fmt.Sprintf("Required flag \"%s\" is not passed.", field)},
		[]string{fmt.Sprintf("Ensure value for flag \"%s\" is correctly provided.", field)},
	)
}

func ErrInvalidEmailFormat(email string) error {
	return errors.New(ErrInvalidEmailFormatCode, errors.Alert,
		[]string{"Invalid email format provided."},
		[]string{fmt.Sprintf("The provided email '%s' is not a valid email format.", email)},
		[]string{"The email provided for the Kanvas snapshot request is not in the correct format."},
		[]string{"Ensure the email address follows the correct format (e.g., user@example.com)."},
	)
}

func ErrGitHubAuth(body string) error {
	return errors.New(ErrGitHubAuthCode, errors.Alert,
		[]string{"GitHub API authentication failed (bad credentials)."},
		[]string{fmt.Sprintf("Error: GitHub API authentication failed due to bad credentials. Body: %s", body)},
		[]string{"GitHub API returned a 401 Unauthorized or bad credentials error."},
		[]string{"Check that your GitHub workflow access token is valid and has the correct permissions."},
	)
}

func ErrGitHubDispatchFailed(statusCode int, body string) error {
	return errors.New(ErrGitHubDispatchFailedCode, errors.Alert,
		[]string{"Snapshot workflow dispatch to GitHub failed."},
		[]string{fmt.Sprintf("Status Code: %d, Body: %s", statusCode, body)},
		[]string{"The GitHub Actions workflow dispatch endpoint returned an unexpected status code."},
		[]string{"Check that the workflow access token is valid, that the workflow file exists on the default branch, and that the request payload is correct."},
	)
}
