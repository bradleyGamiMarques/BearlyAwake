function handler(event) {
  var request = event.request;
  var headers = request.headers;

  // Host header is always lowercased in CloudFront functions
  // e.g. "pr-123.preview.bearlyawake.io"
  var hostHeader = headers.host && headers.host.value;
  if (!hostHeader) {
    return request;
  }

  // Match hosts of the form: pr-<id>.preview.bearlyawake.io
  // Capture the "<id>" part so we can build /pr-<id>/ prefix
  var match = hostHeader.match(/^pr-([a-zA-Z0-9_-]+)\.preview\./);
  if (!match) {
    // Not a PR preview host; leave unchanged
    return request;
  }

  var prId = match[1];
  var uri = request.uri || "/";

  // Do NOT rewrite API calls. Let /api/* go to the API origin unchanged.
  if (uri.indexOf("/api/") === 0) {
    return request;
  }

  var prefix = "/pr-" + prId;

  // If root request ("/"), rewrite to the PR's index.html
  // so https://pr-123.preview.bearlyawake.io/ -> /pr-123/index.html
  if (uri === "/") {
    request.uri = prefix + "/index.html";
    return request;
  }

  // For everything else, just prepend the PR prefix:
  //   /assets/foo.js -> /pr-123/assets/foo.js
  request.uri = prefix + uri;

  return request;
}
