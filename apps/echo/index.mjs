export default async function (request) {
  if (request.method !== 'POST') {
    return new Response('Method not allowed', { status: 405, headers: { Allow: 'POST' } });
  }

  try {
    return Response.json(await request.json());
  } catch {
    return Response.json({ error: 'Expected a JSON body' }, { status: 400 });
  }
}
