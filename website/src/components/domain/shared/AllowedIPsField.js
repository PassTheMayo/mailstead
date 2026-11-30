import FormTextarea from '@/components/FormTextarea';

// AllowedIPsField lists the IP addresses and ranges an API key or mailbox may be used from, for a field checked by
// ipListSchema
export default function AllowedIPsField({ formik, name, label, ...props }) {
    return (
        <FormTextarea
            formik={formik}
            name={name}
            label={label}
            placeholder={'203.0.113.5\n198.51.100.0/24'}
            description="One IPv4 or IPv6 address, or CIDR range, per line. Leave empty to allow any address."
            {...props}
        />
    );
}