export default function PageTitle({
    title = 'No title',
    description = 'No description',
    addons = null
}) {
    return (
        <section className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between md:pb-2">
            <div className="min-w-0">
                <h1 className="text-2xl font-semibold tracking-tight md:text-3xl">{title}</h1>
                <p className="mt-1.5 text-sm text-muted-foreground md:text-base">{description}</p>
            </div>
            {
                addons
                    ? <div className="flex items-center gap-2">{addons}</div>
                    : null
            }
        </section>
    );
}