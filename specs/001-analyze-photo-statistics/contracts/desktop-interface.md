# Desktop Interface Contract

The React interface communicates with local Go methods through Wails bindings. This is an
in-process desktop contract, not a network API. Results and paths stay local.

## SelectFolder

- **Input**: None.
- **Success**: A selected absolute folder path, or an explicit cancellation result.
- **Failure**: A visible error describing why selection failed.
- **State**: Cancellation does not start analysis or discard displayed results.

## AnalyzeFolder

- **Input**: The selected folder path.
- **In progress**: Show the selected folder and an activity indicator while the asynchronous
  call is pending. Prevent a second analysis from replacing the active request.
- **Success**: Return the selected path, inspected-image count, the eight distributions, and
  a list of issues as defined in [data-model.md](../data-model.md). A successful response may
  contain no images or may be incomplete. Replacing the displayed collection occurs only
  after this response.
- **Failure**: Return an error if the selected folder itself cannot be inspected; show that
  error and retain the previous results. Failures for individual images or descendant folders
  are included as issues so accessible images can still be counted.

## Display Requirements

- Charts show labels, counts, and percentages based on the inspected total. Metadata charts
  also show the unknown count, including zero; unavailable values are not fabricated.
- Show supported formats, inspected count, issue counts by kind, and affected paths and reasons.
- Show distinct empty and no-known-values states; never divide by zero.
- Make the no-follow folder-link policy visible. No upload, user account, editing, export, or
  persistent collection storage is provided.
