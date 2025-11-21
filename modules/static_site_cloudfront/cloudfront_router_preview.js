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

  var prId = match[1]; // "123" from "pr-123.preview.bearlyawake.io"
  var prefix = '/pr-' + prId;

  // Normalize URI
  var uri = request.uri || '/';

  // If the URI is already prefixed with /pr-<id>, do nothing
  // This prevents double-prefixing on internal links or redirects.
  if (uri === prefix || uri.startsWith(prefix + '/')) {
    return request;
  }

  // If root request ("/"), rewrite to the PR's index.html
  // so https://pr-123.preview.bearlyawake.io/ -> /pr-123/index.html
  if (uri === '/') {
    request.uri = prefix + '/index.html';
    return request;
  }

  // For everything else, just prepend the PR prefix:
  //   /assets/foo.js -> /pr-123/assets/foo.js
  request.uri = prefix + uri;

  return request;
}
