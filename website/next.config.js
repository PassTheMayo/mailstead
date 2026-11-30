const isDevelopment = process.env.NODE_ENV === 'development';

// The production build is a static export embedded into the Go server, which also serves the API. During development
// the API requests are passed on to a Go server started separately (see the README).
module.exports = {
    poweredByHeader: false,
    output: isDevelopment ? undefined : 'export',
    images: {
        unoptimized: true
    },
    ...(isDevelopment
        ? {
            rewrites: () => Promise.resolve([
                { source: '/api/:path*', destination: `${process.env.MAILSTEAD_API_URL || 'http://127.0.0.1:8080'}/api/:path*` }
            ])
        }
        : {})
};