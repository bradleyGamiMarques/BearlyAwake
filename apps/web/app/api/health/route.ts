// Liveness probe for the ALB target group. Returns 200 unless the Node
// runtime itself is wedged. Intentionally does NOT check downstream
// dependencies (Cognito reachability, etc.) — a failing dependency
// shouldn't pull a task out of the load balancer. If we ever need a
// readiness gate that bounces tasks on dependency failure, put it on a
// separate /api/readiness route.
//
// force-dynamic so Next never tries to static-render this at build time
// or cache it at runtime. The ALB hits this every few seconds; caching
// would defeat the point.

export const dynamic = 'force-dynamic';

export const GET = () => Response.json({ status: 'ok' });
