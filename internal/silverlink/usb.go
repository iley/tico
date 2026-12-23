package silverlink

/*
#cgo darwin CFLAGS: -I/opt/homebrew/include -I/usr/local/include
#cgo darwin LDFLAGS: -L/opt/homebrew/lib -L/usr/local/lib -lusb-1.0
#cgo linux LDFLAGS: -lusb-1.0
#include <libusb-1.0/libusb.h>

// A SilverLink bridges USB bulk endpoints to the calculator's 2.5 mm port.
static int endpoints(libusb_device_handle *h, unsigned char *in, unsigned char *out, int *size) {
    struct libusb_config_descriptor *cfg;
    int rc = libusb_get_active_config_descriptor(libusb_get_device(h), &cfg);
    if (rc < 0) return rc;
    if (cfg->bNumInterfaces && cfg->interface[0].num_altsetting) {
        const struct libusb_interface_descriptor *iface = cfg->interface[0].altsetting;
        for (int i=0; i<iface->bNumEndpoints; i++) {
            const struct libusb_endpoint_descriptor *ep = &iface->endpoint[i];
            if ((ep->bmAttributes & 3) != LIBUSB_TRANSFER_TYPE_BULK) continue;
            if (ep->bEndpointAddress & LIBUSB_ENDPOINT_IN) {
                *in = ep->bEndpointAddress;
                *size = ep->wMaxPacketSize;
            } else *out = ep->bEndpointAddress;
        }
    }
    libusb_free_config_descriptor(cfg);
    return (*in && *out && *size) ? 0 : LIBUSB_ERROR_NOT_FOUND;
}
*/
import "C"
import (
	"fmt"
	"io"
)

type Cable struct {
	ctx          *C.libusb_context
	handle       *C.libusb_device_handle
	in, out      C.uchar
	buf, pending []byte
}

func usbError(code C.int) error {
	if code == C.LIBUSB_ERROR_TIMEOUT {
		return fmt.Errorf("link timed out (turn calculator on, check the plug and return to Home)")
	}
	return fmt.Errorf("USB: %s", C.GoString(C.libusb_error_name(code)))
}

func Open() (*Cable, error) {
	c := new(Cable)
	if rc := C.libusb_init(&c.ctx); rc < 0 {
		return nil, usbError(rc)
	}
	c.handle = C.libusb_open_device_with_vid_pid(c.ctx, 0x0451, 0xe001)
	if c.handle == nil {
		C.libusb_exit(c.ctx)
		return nil, fmt.Errorf("cannot open TI SilverLink (0451:e001), check cable and permissions")
	}
	var size C.int
	var in, out C.uchar
	rc := C.endpoints(c.handle, &in, &out, &size)
	if rc == 0 {
		rc = C.libusb_claim_interface(c.handle, 0)
	}
	if rc < 0 {
		C.libusb_close(c.handle)
		C.libusb_exit(c.ctx)
		return nil, usbError(rc)
	}
	c.in, c.out, c.buf = in, out, make([]byte, size)
	return c, nil
}

func (c *Cable) Close() {
	C.libusb_release_interface(c.handle, 0)
	C.libusb_close(c.handle)
	C.libusb_exit(c.ctx)
}
func (c *Cable) bulk(ep C.uchar, b []byte) (int, error) {
	var n C.int
	rc := C.libusb_bulk_transfer(c.handle, ep, (*C.uchar)(&b[0]), C.int(len(b)), &n, 5000)
	if rc == C.LIBUSB_ERROR_PIPE || rc == C.LIBUSB_ERROR_TIMEOUT {
		// Recover both endpoints for the next command. Never replay a write.
		for _, endpoint := range []C.uchar{c.out, c.in} {
			if reset := C.libusb_clear_halt(c.handle, endpoint); reset < 0 {
				return int(n), fmt.Errorf("clearing stalled SilverLink: %w", usbError(reset))
			}
		}
		return int(n), fmt.Errorf("%w (SilverLink endpoints cleared, check with tico probe)", usbError(rc))
	}
	if rc < 0 {
		return int(n), usbError(rc)
	}
	if n == 0 {
		return 0, io.ErrNoProgress
	}
	return int(n), nil
}
func (c *Cable) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	// One USB packet can contain both an ACK and the next command.
	if len(c.pending) == 0 {
		n, err := c.bulk(c.in, c.buf)
		// A zero-length USB packet may terminate a full-size bulk transfer.
		if err == io.ErrNoProgress {
			n, err = c.bulk(c.in, c.buf)
		}
		if err != nil {
			return 0, err
		}
		c.pending = c.buf[:n]
	}
	n := copy(b, c.pending)
	c.pending = c.pending[n:]
	return n, nil
}
func (c *Cable) Write(b []byte) (int, error) {
	total := 0
	for len(b) > 0 {
		n, err := c.bulk(c.out, b[:min(1024, len(b))])
		total += n
		if err != nil {
			return total, err
		}
		b = b[n:]
	}
	return total, nil
}
