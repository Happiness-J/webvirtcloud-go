package libvirt

import (
	"context"
	"encoding/xml"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

type volumeDomain struct {
	Devices struct {
		Disks []volumeDisk `xml:"disk"`
	} `xml:"devices"`
}

type volumeDisk struct {
	Device       string           `xml:"device,attr"`
	Source       volumeDiskSource `xml:"source"`
	BackingStore *volumeBacking   `xml:"backingStore"`
}

type volumeDiskSource struct {
	File   string `xml:"file,attr"`
	Dev    string `xml:"dev,attr"`
	Dir    string `xml:"dir,attr"`
	Pool   string `xml:"pool,attr"`
	Volume string `xml:"volume,attr"`
}

// volumePoolRef is a libvirt volume named by pool and volume instead of a path.
type volumePoolRef struct {
	Pool   string
	Volume string
}

type volumeBacking struct {
	Source volumeDiskSource `xml:"source"`
	Next   *volumeBacking   `xml:"backingStore"`
}

type volumeSnapshot struct {
	Disks []struct {
		Source       volumeDiskSource `xml:"source"`
		BackingStore *volumeBacking   `xml:"backingStore"`
	} `xml:"disks>disk"`
}

// DomainUsesVolume reports whether a domain or snapshot XML names this path
// as a disk, block device, directory disk, or snapshot backing file. An empty
// backingStore element is not a reference.
func DomainUsesVolume(xmlText, volumePath string) bool {
	volumePath = cleanVolumePath(volumePath)
	if volumePath == "" || strings.TrimSpace(xmlText) == "" {
		return false
	}
	var domain volumeDomain
	if err := xml.Unmarshal([]byte(xmlText), &domain); err == nil {
		for _, disk := range domain.Devices.Disks {
			if diskUsesVolume(disk.Source, disk.BackingStore, volumePath) {
				return true
			}
		}
	}
	var snapshot volumeSnapshot
	if err := xml.Unmarshal([]byte(xmlText), &snapshot); err != nil {
		return false
	}
	for _, disk := range snapshot.Disks {
		if diskUsesVolume(disk.Source, disk.BackingStore, volumePath) {
			return true
		}
	}
	return false
}

func diskUsesVolume(source volumeDiskSource, backing *volumeBacking, volumePath string) bool {
	if volumeSourceMatches(source, volumePath) {
		return true
	}
	for backing != nil {
		if volumeSourceMatches(backing.Source, volumePath) {
			return true
		}
		backing = backing.Next
	}
	return false
}

func volumeSourceMatches(source volumeDiskSource, volumePath string) bool {
	return cleanVolumePath(source.File) == volumePath || cleanVolumePath(source.Dev) == volumePath || cleanVolumePath(source.Dir) == volumePath
}

func volumePoolRefOf(source volumeDiskSource) (volumePoolRef, bool) {
	pool := strings.TrimSpace(source.Pool)
	volume := strings.TrimSpace(source.Volume)
	if ValidateName(pool) != nil || ValidateName(volume) != nil {
		return volumePoolRef{}, false
	}
	return volumePoolRef{Pool: pool, Volume: volume}, true
}

func rememberVolumeSource(remember func(string), source volumeDiskSource) {
	remember(source.File)
	remember(source.Dev)
	remember(source.Dir)
}

func cleanVolumePath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" || !strings.HasPrefix(value, "/") || strings.Contains(value, "..") {
		return ""
	}
	return filepath.Clean(value)
}

// VolumeReference is one guest that still names a volume path. Target is the
// disk device when the domain XML has one; a snapshot-only reference leaves
// it blank.
type VolumeReference struct {
	VM     string
	Target string
}

// volumeReferences lists guests that still reference any of the given paths.
// A domain XML that cannot be read, or a snapshot list that cannot be read,
// fails the whole check. Cancellation stops the scan instead of reporting a
// volume as unused. Paths that are not absolute files are ignored.
func volumeReferences(ctx context.Context, paths []string, list func(context.Context) ([]Domain, error), domainXML func(context.Context, string) (string, error), snapshots func(context.Context, string) ([]string, error), resolve func(context.Context, string, string) (string, error)) (map[string][]VolumeReference, error) {
	wanted := map[string]struct{}{}
	for _, path := range paths {
		if cleaned := cleanVolumePath(path); cleaned != "" {
			wanted[cleaned] = struct{}{}
		}
	}
	if len(wanted) == 0 {
		return map[string][]VolumeReference{}, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	domains, err := list(ctx)
	if err != nil {
		return nil, err
	}
	found := make([]map[string]VolumeReference, len(domains))
	pools := make([]map[volumePoolRef]VolumeReference, len(domains))
	errs := make([]error, len(domains))
	forEachIndex(ctx, len(domains), 8, func(i int) {
		name := domains[i].Name
		xmlText, xmlErr := domainXML(ctx, name)
		if xmlErr != nil {
			errs[i] = xmlErr
			return
		}
		hits := map[string]VolumeReference{}
		recordVolumeHits(hits, name, xmlText, wanted)
		named := map[volumePoolRef]VolumeReference{}
		recordVolumePoolHits(named, name, xmlText)
		xmls, snapErr := snapshots(ctx, name)
		if snapErr != nil {
			errs[i] = snapErr
			return
		}
		for _, snapshotXML := range xmls {
			recordVolumeHits(hits, name, snapshotXML, wanted)
			recordVolumePoolHits(named, name, snapshotXML)
		}
		found[i] = hits
		pools[i] = named
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, item := range errs {
		if item != nil {
			return nil, item
		}
	}
	out := map[string][]VolumeReference{}
	for _, hits := range found {
		paths := make([]string, 0, len(hits))
		for path := range hits {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		for _, path := range paths {
			out[path] = append(out[path], hits[path])
		}
	}
	resolved, err := resolveVolumePoolRefs(ctx, pools, resolve)
	if err != nil {
		return nil, err
	}
	for path, refs := range resolved {
		if _, ok := wanted[path]; ok {
			out[path] = append(out[path], refs...)
		}
	}
	return out, nil
}

func recordVolumePoolHits(hits map[volumePoolRef]VolumeReference, vm, xmlText string) {
	for ref, target := range volumePoolTargets(xmlText) {
		current, seen := hits[ref]
		if !seen {
			hits[ref] = VolumeReference{VM: vm, Target: target}
			continue
		}
		if current.Target == "" && target != "" {
			current.Target = target
			hits[ref] = current
		}
	}
}

func volumePoolTargets(xmlText string) map[volumePoolRef]string {
	out := map[volumePoolRef]string{}
	if strings.TrimSpace(xmlText) == "" {
		return out
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
				Source       volumeDiskSource `xml:"source"`
				BackingStore *volumeBacking   `xml:"backingStore"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &domain); err == nil {
		for _, disk := range domain.Devices.Disks {
			addVolumePoolTarget(out, disk.Source, disk.BackingStore, disk.Target.Dev)
		}
	}
	var snapshot volumeSnapshot
	if err := xml.Unmarshal([]byte(xmlText), &snapshot); err != nil {
		return out
	}
	for _, disk := range snapshot.Disks {
		addVolumePoolTarget(out, disk.Source, disk.BackingStore, "")
	}
	return out
}

func addVolumePoolTarget(out map[volumePoolRef]string, source volumeDiskSource, backing *volumeBacking, target string) {
	target = strings.TrimSpace(target)
	remember := func(source volumeDiskSource) {
		ref, ok := volumePoolRefOf(source)
		if !ok {
			return
		}
		if current, seen := out[ref]; !seen || (current == "" && target != "") {
			out[ref] = target
		}
	}
	remember(source)
	for backing != nil {
		remember(backing.Source)
		backing = backing.Next
	}
}

func resolveVolumePoolRefs(ctx context.Context, found []map[volumePoolRef]VolumeReference, resolve func(context.Context, string, string) (string, error)) (map[string][]VolumeReference, error) {
	if resolve == nil {
		for _, hits := range found {
			if len(hits) > 0 {
				return nil, fmt.Errorf("无法解析存储卷路径")
			}
		}
		return map[string][]VolumeReference{}, nil
	}
	type pending struct {
		ref  volumePoolRef
		item VolumeReference
	}
	var jobs []pending
	for _, hits := range found {
		for ref, item := range hits {
			jobs = append(jobs, pending{ref: ref, item: item})
		}
	}
	if len(jobs) == 0 {
		return map[string][]VolumeReference{}, nil
	}
	paths := make([]string, len(jobs))
	errs := make([]error, len(jobs))
	forEachIndex(ctx, len(jobs), 8, func(i int) {
		path, err := resolve(ctx, jobs[i].ref.Pool, jobs[i].ref.Volume)
		if err != nil {
			errs[i] = err
			return
		}
		paths[i] = cleanVolumePath(path)
		if paths[i] == "" {
			errs[i] = fmt.Errorf("卷路径无效")
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, item := range errs {
		if item != nil {
			return nil, item
		}
	}
	out := map[string][]VolumeReference{}
	for i, job := range jobs {
		out[paths[i]] = append(out[paths[i]], job.item)
	}
	return out, nil
}

func recordVolumeHits(hits map[string]VolumeReference, vm, xmlText string, wanted map[string]struct{}) {
	for path, target := range volumeTargets(xmlText) {
		if _, ok := wanted[path]; !ok {
			continue
		}
		current, seen := hits[path]
		if !seen {
			hits[path] = VolumeReference{VM: vm, Target: target}
			continue
		}
		if current.Target == "" && target != "" {
			current.Target = target
			hits[path] = current
		}
	}
}

// volumeTargets returns cleaned disk and backing paths named by domain or
// snapshot XML. The target device is kept when the XML has one.
func volumeTargets(xmlText string) map[string]string {
	out := map[string]string{}
	if strings.TrimSpace(xmlText) == "" {
		return out
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
				Source       volumeDiskSource `xml:"source"`
				BackingStore *volumeBacking   `xml:"backingStore"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &domain); err == nil {
		for _, disk := range domain.Devices.Disks {
			addVolumeTarget(out, disk.Source, disk.BackingStore, disk.Target.Dev)
		}
	}
	var snapshot volumeSnapshot
	if err := xml.Unmarshal([]byte(xmlText), &snapshot); err != nil {
		return out
	}
	for _, disk := range snapshot.Disks {
		addVolumeTarget(out, disk.Source, disk.BackingStore, "")
	}
	return out
}

func addVolumeTarget(out map[string]string, source volumeDiskSource, backing *volumeBacking, target string) {
	target = strings.TrimSpace(target)
	remember := func(path string) {
		path = cleanVolumePath(path)
		if path == "" {
			return
		}
		if current, ok := out[path]; !ok || (current == "" && target != "") {
			out[path] = target
		}
	}
	rememberVolumeSource(remember, source)
	for backing != nil {
		rememberVolumeSource(remember, backing.Source)
		backing = backing.Next
	}
}

// poolReferenceUsers lists guests that name any of the pool paths as a disk,
// block device, directory disk, snapshot backing file, or qcow2 chain. The
// image probe receives each guest's top-level disk files and returns their
// backing files. One unreadable domain, snapshot, or image fails the scan.
func poolReferenceUsers(ctx context.Context, paths []string, list func(context.Context) ([]Domain, error), domainXML func(context.Context, string) (string, error), snapshots func(context.Context, string) ([]string, error), backing func(context.Context, string, string) ([]string, error), resolve func(context.Context, string, string) (string, error)) ([]string, error) {
	wanted := map[string]struct{}{}
	for _, path := range paths {
		if cleaned := cleanVolumePath(path); cleaned != "" {
			wanted[cleaned] = struct{}{}
		}
	}
	if len(wanted) == 0 {
		return nil, nil
	}
	domains, err := list(ctx)
	if err != nil {
		return nil, err
	}
	found := make([]map[string]struct{}, len(domains))
	names := make([]string, len(domains))
	pools := make([]map[volumePoolRef]struct{}, len(domains))
	errs := make([]error, len(domains))
	forEachIndex(ctx, len(domains), 4, func(i int) {
		name := domains[i].Name
		names[i] = name
		xmlText, xmlErr := domainXML(ctx, name)
		if xmlErr != nil {
			errs[i] = xmlErr
			return
		}
		hits := map[string]struct{}{}
		for path := range volumeTargets(xmlText) {
			if _, ok := wanted[path]; ok {
				hits[name] = struct{}{}
			}
		}
		named := map[volumePoolRef]struct{}{}
		for ref := range volumePoolTargets(xmlText) {
			named[ref] = struct{}{}
		}
		xmls, snapErr := snapshots(ctx, name)
		if snapErr != nil {
			errs[i] = snapErr
			return
		}
		for _, snapshotXML := range xmls {
			for path := range volumeTargets(snapshotXML) {
				if _, ok := wanted[path]; ok {
					hits[name] = struct{}{}
				}
			}
			for ref := range volumePoolTargets(snapshotXML) {
				named[ref] = struct{}{}
			}
		}
		pools[i] = named
		for _, disk := range volumeDiskPaths(xmlText) {
			chain, chainErr := backing(ctx, name, disk)
			if chainErr != nil {
				errs[i] = chainErr
				return
			}
			for _, item := range chain {
				if _, ok := wanted[item]; ok {
					hits[name] = struct{}{}
				}
			}
		}
		found[i] = hits
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, item := range errs {
		if item != nil {
			return nil, item
		}
	}
	resolved, err := resolvePoolReferenceUsers(ctx, names, pools, wanted, resolve)
	if err != nil {
		return nil, err
	}
	for i, name := range resolved {
		if name == "" {
			continue
		}
		if found[i] == nil {
			found[i] = map[string]struct{}{}
		}
		found[i][name] = struct{}{}
	}
	seen := map[string]struct{}{}
	var out []string
	for _, hits := range found {
		for name := range hits {
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}

func resolvePoolReferenceUsers(ctx context.Context, domainNames []string, found []map[volumePoolRef]struct{}, wanted map[string]struct{}, resolve func(context.Context, string, string) (string, error)) ([]string, error) {
	type pending struct {
		index int
		ref   volumePoolRef
	}
	var jobs []pending
	for i, hits := range found {
		for ref := range hits {
			jobs = append(jobs, pending{index: i, ref: ref})
		}
	}
	if len(jobs) == 0 {
		return nil, nil
	}
	if resolve == nil {
		return nil, fmt.Errorf("无法解析存储卷路径")
	}
	names := make([]string, len(found))
	errs := make([]error, len(jobs))
	forEachIndex(ctx, len(jobs), 8, func(i int) {
		path, err := resolve(ctx, jobs[i].ref.Pool, jobs[i].ref.Volume)
		if err != nil {
			errs[i] = err
			return
		}
		cleaned := cleanVolumePath(path)
		if cleaned == "" {
			errs[i] = fmt.Errorf("卷路径无效")
			return
		}
		if _, ok := wanted[cleaned]; ok {
			names[jobs[i].index] = domainNames[jobs[i].index]
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, item := range errs {
		if item != nil {
			return nil, item
		}
	}
	return names, nil
}

// volumeUsers lists guests that still reference volumePath. A domain XML that
// cannot be read, or a snapshot list that cannot be read, fails the check.
// Cancellation stops the scan instead of reporting the volume as unused.
func volumeUsers(ctx context.Context, volumePath string, list func(context.Context) ([]Domain, error), domainXML func(context.Context, string) (string, error), snapshots func(context.Context, string) ([]string, error)) ([]string, error) {
	refs, err := volumeReferences(ctx, []string{volumePath}, list, domainXML, snapshots, nil)
	if err != nil {
		return nil, err
	}
	path := cleanVolumePath(volumePath)
	if path == "" {
		return nil, fmt.Errorf("卷路径无效")
	}
	out := make([]string, 0, len(refs[path]))
	for _, ref := range refs[path] {
		if ref.VM != "" {
			out = append(out, ref.VM)
		}
	}
	return out, nil
}

// volumeDiskPaths lists absolute file and directory disks in domain XML.
// Block devices are not qcow2 files, so they are not probed for a backing chain.
func volumeDiskPaths(xmlText string) []string {
	out := map[string]struct{}{}
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Source volumeDiskSource `xml:"source"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &domain); err != nil {
		return nil
	}
	for _, disk := range domain.Devices.Disks {
		if path := cleanVolumePath(disk.Source.File); path != "" {
			out[path] = struct{}{}
		}
		if path := cleanVolumePath(disk.Source.Dir); path != "" {
			out[path] = struct{}{}
		}
	}
	paths := make([]string, 0, len(out))
	for path := range out {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// backingFilesFromInfo reads the backing file lines printed by
// qemu-img info --backing-chain. The image being inspected is not included.
// A relative backing name is kept when qemu-img also prints its actual path.
func backingFilesFromInfo(text string) []string {
	var out []string
	seen := map[string]struct{}{}
	for _, line := range strings.Split(text, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "backing file" {
			continue
		}
		path := backingPathFromInfo(value)
		if path == "" {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		out = append(out, path)
	}
	return out
}

func backingPathFromInfo(value string) string {
	value = strings.TrimSpace(value)
	if marker := strings.Index(value, "(actual path:"); marker >= 0 {
		actual := strings.TrimSpace(value[marker+len("(actual path:"):])
		actual = strings.TrimSuffix(actual, ")")
		if path := cleanResolvedVolumePath(actual); path != "" {
			return path
		}
	}
	return cleanVolumePath(value)
}

func cleanResolvedVolumePath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" || !strings.HasPrefix(value, "/") || strings.ContainsAny(value, "\n\r\x00") {
		return ""
	}
	return filepath.Clean(value)
}
