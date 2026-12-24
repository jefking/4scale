import slugify from 'slugify';

export default async function (request) {
  if (request.method !== 'GET') {
    return new Response('Method not allowed', { status: 405, headers: { Allow: 'GET' } });
  }

  const text = new URL(request.url).searchParams.get('text');
  if (!text) return Response.json({ error: 'Expected a text query parameter' }, { status: 400 });

  return Response.json({ slug: slugify(text, { lower: true, strict: true }) });
}
