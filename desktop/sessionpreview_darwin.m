#import "sessionpreview_darwin.h"
#import <Network/Network.h>
#import <QuartzCore/QuartzCore.h>

// All store and page updates run on the AppKit thread. A Go snapshot retires
// the store even when all of its tabs are parked or already closed.
static NSMutableDictionary<NSString *, NSDictionary *> *routes;
static NSMutableDictionary<NSString *, WKWebsiteDataStore *> *stores;
void lolaSetNativeLease(const char *raw, const char *address, const char *port) {
    NSString *token = [NSString stringWithUTF8String:raw];
    NSURL *url = [NSURL URLWithString:[NSString stringWithUTF8String:address]];
    NSString *relay = [NSString stringWithUTF8String:port];
    void (^update)(void) = ^{
        if (url.host.length) {
            if (!routes) routes = [NSMutableDictionary new];
            routes[token] = @{@"url":url, @"port":relay};
        } else {
            [routes removeObjectForKey:token];
            [stores removeObjectForKey:token];
            [NSNotificationCenter.defaultCenter postNotificationName:@"LolaPreviewRetired" object:token];
        }
    };
    if (NSThread.isMainThread) update(); else dispatch_async(dispatch_get_main_queue(), update);
}

static BOOL sameSite(NSURL *site, NSURL *url) {
    if (!url.host.length || url.user || url.password) return NO;
    NSNumber *standard = [site.scheme.lowercaseString isEqual:@"https"] ? @443 : @80;
    return [site.scheme.lowercaseString isEqual:url.scheme.lowercaseString] &&
           [site.host.lowercaseString isEqual:url.host.lowercaseString] &&
           [(site.port ?: standard) isEqual:(url.port ?: standard)];
}

WKWebsiteDataStore *lolaSessionStore(NSDictionary *route) {
    // Reopening the same live lease restores its login. A reallocated port or
    // another session gets a new lease even if the site uses the same cookies.
    if (!stores) stores = [NSMutableDictionary new];
    NSString *token = route[@"token"];
    NSURL *url = [NSURL URLWithString:route[@"url"]];
    NSDictionary *authorized = routes[token];
    if (!authorized || !sameSite(authorized[@"url"],url)) return nil;
    WKWebsiteDataStore *store = [stores objectForKey:token];
    if (!store) {
        store = WKWebsiteDataStore.nonPersistentDataStore;
        nw_endpoint_t endpoint = nw_endpoint_create_host("127.0.0.1", [authorized[@"port"] UTF8String]);
        nw_proxy_config_t proxy = nw_proxy_config_create_http_connect(endpoint, nil);
        nw_proxy_config_set_username_and_password(proxy, "lola", token.UTF8String);
        nw_proxy_config_add_match_domain(proxy, url.host.UTF8String);
        nw_proxy_config_set_failover_allowed(proxy, false);
        store.proxyConfigurations = @[proxy];
        [stores setObject:store forKey:token];
    }
    return store;
}

@implementation LolaSessionPage
- (BOOL)owns:(NSURL *)url {
    return sameSite(self.site,url);
}
- (NSView *)hitTest:(NSPoint)point {
    NSPoint local = [self convertPoint:point fromView:self.superview];
    for (NSValue *box in self.holes) if (NSPointInRect(local, box.rectValue)) return nil;
    return [super hitTest:point];
}
- (void)placeIn:(WKWebView *)host geometry:(NSDictionary *)args {
    CGFloat viewport = [args[@"viewport"] doubleValue], logical = [args[@"logical"] doubleValue];
    if (!(viewport > 0 && logical > 0)) { self.hidden = YES; return; }
    CGFloat scale = NSWidth(host.bounds) / viewport;
    NSRect rect = NSMakeRect([args[@"x"] doubleValue]*scale, [args[@"y"] doubleValue]*scale,
                             [args[@"width"] doubleValue]*scale, [args[@"height"] doubleValue]*scale);
    if (!host.isFlipped) rect.origin.y = NSHeight(host.bounds) - NSMaxY(rect);
    if (NSIsEmptyRect(rect)) { self.hidden = YES; return; }
    self.frame = rect;
    self.pageZoom = NSWidth(rect) / logical;

    CGMutablePathRef cutouts = CGPathCreateMutable();
    for (NSDictionary *r in args[@"holes"]) {
        NSRect hole = NSMakeRect([r[@"x"] doubleValue]*scale, [r[@"y"] doubleValue]*scale,
                                 [r[@"w"] doubleValue]*scale, [r[@"h"] doubleValue]*scale);
        if (!self.isFlipped) hole.origin.y = NSHeight(self.bounds) - NSMaxY(hole);

        CGPathAddRect(cutouts, NULL, hole);
    }
    NSMutableArray *controls = [NSMutableArray new];
    for (NSDictionary *r in args[@"controls"]) {
        NSRect hit = NSMakeRect([r[@"x"] doubleValue]*scale, [r[@"y"] doubleValue]*scale,
                                [r[@"w"] doubleValue]*scale, [r[@"h"] doubleValue]*scale);
        if (!self.isFlipped) hit.origin.y = NSHeight(self.bounds) - NSMaxY(hit);
        [controls addObject:[NSValue valueWithRect:hit]];
    }
    self.holes = controls;
    self.wantsLayer = YES;
    CAShapeLayer *mask = [CAShapeLayer layer];
    mask.frame = self.bounds;
    CGPathRef bounds = CGPathCreateWithRect(self.bounds, NULL);
    if (@available(macOS 14.0, *)) {
        CGPathRef visible = CGPathCreateCopyBySubtractingPath(bounds, cutouts, false);
        mask.path = visible;
        if (visible) CGPathRelease(visible);
    }
    CGPathRelease(bounds);
    self.layer.mask = [args[@"holes"] count] ? mask : nil;
    CGPathRelease(cutouts);
    self.hidden = NO;
}
@end
