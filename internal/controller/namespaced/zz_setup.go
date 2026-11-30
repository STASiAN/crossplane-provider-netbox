// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	aggregate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/aggregate"
	asn "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/asn"
	asnrange "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/asnrange"
	availableasn "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/availableasn"
	availableipaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/availableipaddress"
	availableprefix "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/availableprefix"
	availablevlan "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/availablevlan"
	cable "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/cable"
	cablebundle "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/cablebundle"
	circuit "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuit"
	circuitgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuitgroup"
	circuitgroupassignment "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuitgroupassignment"
	circuitprovider "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuitprovider"
	circuitprovideraccount "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuitprovideraccount"
	circuitprovidernetwork "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuitprovidernetwork"
	circuittermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuittermination"
	circuittype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/circuittype"
	cluster "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/cluster"
	clustergroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/clustergroup"
	clustertype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/clustertype"
	configcontext "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/configcontext"
	configcontextprofile "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/configcontextprofile"
	configtemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/configtemplate"
	consoleporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/consoleporttemplate"
	consoleserverporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/consoleserverporttemplate"
	contact "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/contact"
	contactassignment "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/contactassignment"
	contactgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/contactgroup"
	contactrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/contactrole"
	customfield "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/customfield"
	customfieldchoiceset "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/customfieldchoiceset"
	customlink "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/customlink"
	datasource "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/datasource"
	device "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/device"
	devicebay "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicebay"
	devicebaytemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicebaytemplate"
	deviceconsoleport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/deviceconsoleport"
	deviceconsoleserverport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/deviceconsoleserverport"
	devicefrontport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicefrontport"
	deviceinterface "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/deviceinterface"
	deviceinterfaceprimarymacaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/deviceinterfaceprimarymacaddress"
	devicemodulebay "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicemodulebay"
	deviceoobip "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/deviceoobip"
	devicepoweroutlet "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicepoweroutlet"
	devicepowerport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicepowerport"
	devicerearport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicerearport"
	devicerole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicerole"
	devicetag "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicetag"
	devicetype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/devicetype"
	eventrule "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/eventrule"
	exporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/exporttemplate"
	fhrpgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/fhrpgroup"
	fhrpgroupassignment "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/fhrpgroupassignment"
	frontporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/frontporttemplate"
	group "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/group"
	ikepolicy "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ikepolicy"
	ikeproposal "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ikeproposal"
	interfacetemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/interfacetemplate"
	inventoryitem "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/inventoryitem"
	inventoryitemrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/inventoryitemrole"
	inventoryitemtemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/inventoryitemtemplate"
	ipaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ipaddress"
	ipamrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ipamrole"
	iprange "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/iprange"
	ipsecpolicy "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ipsecpolicy"
	ipsecprofile "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ipsecprofile"
	ipsecproposal "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ipsecproposal"
	l2vpn "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/l2vpn"
	l2vpntermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/l2vpntermination"
	location "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/location"
	macaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/macaddress"
	manufacturer "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/manufacturer"
	module "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/module"
	modulebaytemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/modulebaytemplate"
	moduletype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/moduletype"
	moduletypeprofile "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/moduletypeprofile"
	notificationgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/notificationgroup"
	owner "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/owner"
	ownergroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/ownergroup"
	permission "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/permission"
	platform "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/platform"
	powerfeed "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/powerfeed"
	poweroutlettemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/poweroutlettemplate"
	powerpanel "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/powerpanel"
	powerporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/powerporttemplate"
	prefix "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/prefix"
	primaryip "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/primaryip"
	rack "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/rack"
	rackgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/rackgroup"
	rackreservation "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/rackreservation"
	rackrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/rackrole"
	racktype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/racktype"
	rearporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/rearporttemplate"
	region "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/region"
	rir "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/rir"
	routetarget "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/routetarget"
	service "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/service"
	servicetemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/servicetemplate"
	site "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/site"
	sitegroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/sitegroup"
	tag "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/tag"
	tenant "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/tenant"
	tenantgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/tenantgroup"
	token "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/token"
	user "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/user"
	virtualchassis "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualchassis"
	virtualchassismaster "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualchassismaster"
	virtualcircuit "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualcircuit"
	virtualcircuittermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualcircuittermination"
	virtualcircuittype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualcircuittype"
	virtualdevicecontext "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualdevicecontext"
	virtualdisk "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualdisk"
	virtualmachine "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualmachine"
	virtualmachineinterface "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualmachineinterface"
	virtualmachineinterfaceprimarymacaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualmachineinterfaceprimarymacaddress"
	virtualmachinetype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/virtualmachinetype"
	vlan "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vlan"
	vlangroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vlangroup"
	vlantranslationpolicy "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vlantranslationpolicy"
	vlantranslationrule "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vlantranslationrule"
	vpntunnel "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vpntunnel"
	vpntunnelgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vpntunnelgroup"
	vpntunneltermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vpntunneltermination"
	vrf "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/vrf"
	webhook "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/webhook"
	wirelesslan "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/wirelesslan"
	wirelesslangroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/wirelesslangroup"
	wirelesslink "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/netbox/wirelesslink"
	providerconfig "github.com/STASiAN/crossplane-provider-netbox/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		aggregate.Setup,
		asn.Setup,
		asnrange.Setup,
		availableasn.Setup,
		availableipaddress.Setup,
		availableprefix.Setup,
		availablevlan.Setup,
		cable.Setup,
		cablebundle.Setup,
		circuit.Setup,
		circuitgroup.Setup,
		circuitgroupassignment.Setup,
		circuitprovider.Setup,
		circuitprovideraccount.Setup,
		circuitprovidernetwork.Setup,
		circuittermination.Setup,
		circuittype.Setup,
		cluster.Setup,
		clustergroup.Setup,
		clustertype.Setup,
		configcontext.Setup,
		configcontextprofile.Setup,
		configtemplate.Setup,
		consoleporttemplate.Setup,
		consoleserverporttemplate.Setup,
		contact.Setup,
		contactassignment.Setup,
		contactgroup.Setup,
		contactrole.Setup,
		customfield.Setup,
		customfieldchoiceset.Setup,
		customlink.Setup,
		datasource.Setup,
		device.Setup,
		devicebay.Setup,
		devicebaytemplate.Setup,
		deviceconsoleport.Setup,
		deviceconsoleserverport.Setup,
		devicefrontport.Setup,
		deviceinterface.Setup,
		deviceinterfaceprimarymacaddress.Setup,
		devicemodulebay.Setup,
		deviceoobip.Setup,
		devicepoweroutlet.Setup,
		devicepowerport.Setup,
		devicerearport.Setup,
		devicerole.Setup,
		devicetag.Setup,
		devicetype.Setup,
		eventrule.Setup,
		exporttemplate.Setup,
		fhrpgroup.Setup,
		fhrpgroupassignment.Setup,
		frontporttemplate.Setup,
		group.Setup,
		ikepolicy.Setup,
		ikeproposal.Setup,
		interfacetemplate.Setup,
		inventoryitem.Setup,
		inventoryitemrole.Setup,
		inventoryitemtemplate.Setup,
		ipaddress.Setup,
		ipamrole.Setup,
		iprange.Setup,
		ipsecpolicy.Setup,
		ipsecprofile.Setup,
		ipsecproposal.Setup,
		l2vpn.Setup,
		l2vpntermination.Setup,
		location.Setup,
		macaddress.Setup,
		manufacturer.Setup,
		module.Setup,
		modulebaytemplate.Setup,
		moduletype.Setup,
		moduletypeprofile.Setup,
		notificationgroup.Setup,
		owner.Setup,
		ownergroup.Setup,
		permission.Setup,
		platform.Setup,
		powerfeed.Setup,
		poweroutlettemplate.Setup,
		powerpanel.Setup,
		powerporttemplate.Setup,
		prefix.Setup,
		primaryip.Setup,
		rack.Setup,
		rackgroup.Setup,
		rackreservation.Setup,
		rackrole.Setup,
		racktype.Setup,
		rearporttemplate.Setup,
		region.Setup,
		rir.Setup,
		routetarget.Setup,
		service.Setup,
		servicetemplate.Setup,
		site.Setup,
		sitegroup.Setup,
		tag.Setup,
		tenant.Setup,
		tenantgroup.Setup,
		token.Setup,
		user.Setup,
		virtualchassis.Setup,
		virtualchassismaster.Setup,
		virtualcircuit.Setup,
		virtualcircuittermination.Setup,
		virtualcircuittype.Setup,
		virtualdevicecontext.Setup,
		virtualdisk.Setup,
		virtualmachine.Setup,
		virtualmachineinterface.Setup,
		virtualmachineinterfaceprimarymacaddress.Setup,
		virtualmachinetype.Setup,
		vlan.Setup,
		vlangroup.Setup,
		vlantranslationpolicy.Setup,
		vlantranslationrule.Setup,
		vpntunnel.Setup,
		vpntunnelgroup.Setup,
		vpntunneltermination.Setup,
		vrf.Setup,
		webhook.Setup,
		wirelesslan.Setup,
		wirelesslangroup.Setup,
		wirelesslink.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		aggregate.SetupGated,
		asn.SetupGated,
		asnrange.SetupGated,
		availableasn.SetupGated,
		availableipaddress.SetupGated,
		availableprefix.SetupGated,
		availablevlan.SetupGated,
		cable.SetupGated,
		cablebundle.SetupGated,
		circuit.SetupGated,
		circuitgroup.SetupGated,
		circuitgroupassignment.SetupGated,
		circuitprovider.SetupGated,
		circuitprovideraccount.SetupGated,
		circuitprovidernetwork.SetupGated,
		circuittermination.SetupGated,
		circuittype.SetupGated,
		cluster.SetupGated,
		clustergroup.SetupGated,
		clustertype.SetupGated,
		configcontext.SetupGated,
		configcontextprofile.SetupGated,
		configtemplate.SetupGated,
		consoleporttemplate.SetupGated,
		consoleserverporttemplate.SetupGated,
		contact.SetupGated,
		contactassignment.SetupGated,
		contactgroup.SetupGated,
		contactrole.SetupGated,
		customfield.SetupGated,
		customfieldchoiceset.SetupGated,
		customlink.SetupGated,
		datasource.SetupGated,
		device.SetupGated,
		devicebay.SetupGated,
		devicebaytemplate.SetupGated,
		deviceconsoleport.SetupGated,
		deviceconsoleserverport.SetupGated,
		devicefrontport.SetupGated,
		deviceinterface.SetupGated,
		deviceinterfaceprimarymacaddress.SetupGated,
		devicemodulebay.SetupGated,
		deviceoobip.SetupGated,
		devicepoweroutlet.SetupGated,
		devicepowerport.SetupGated,
		devicerearport.SetupGated,
		devicerole.SetupGated,
		devicetag.SetupGated,
		devicetype.SetupGated,
		eventrule.SetupGated,
		exporttemplate.SetupGated,
		fhrpgroup.SetupGated,
		fhrpgroupassignment.SetupGated,
		frontporttemplate.SetupGated,
		group.SetupGated,
		ikepolicy.SetupGated,
		ikeproposal.SetupGated,
		interfacetemplate.SetupGated,
		inventoryitem.SetupGated,
		inventoryitemrole.SetupGated,
		inventoryitemtemplate.SetupGated,
		ipaddress.SetupGated,
		ipamrole.SetupGated,
		iprange.SetupGated,
		ipsecpolicy.SetupGated,
		ipsecprofile.SetupGated,
		ipsecproposal.SetupGated,
		l2vpn.SetupGated,
		l2vpntermination.SetupGated,
		location.SetupGated,
		macaddress.SetupGated,
		manufacturer.SetupGated,
		module.SetupGated,
		modulebaytemplate.SetupGated,
		moduletype.SetupGated,
		moduletypeprofile.SetupGated,
		notificationgroup.SetupGated,
		owner.SetupGated,
		ownergroup.SetupGated,
		permission.SetupGated,
		platform.SetupGated,
		powerfeed.SetupGated,
		poweroutlettemplate.SetupGated,
		powerpanel.SetupGated,
		powerporttemplate.SetupGated,
		prefix.SetupGated,
		primaryip.SetupGated,
		rack.SetupGated,
		rackgroup.SetupGated,
		rackreservation.SetupGated,
		rackrole.SetupGated,
		racktype.SetupGated,
		rearporttemplate.SetupGated,
		region.SetupGated,
		rir.SetupGated,
		routetarget.SetupGated,
		service.SetupGated,
		servicetemplate.SetupGated,
		site.SetupGated,
		sitegroup.SetupGated,
		tag.SetupGated,
		tenant.SetupGated,
		tenantgroup.SetupGated,
		token.SetupGated,
		user.SetupGated,
		virtualchassis.SetupGated,
		virtualchassismaster.SetupGated,
		virtualcircuit.SetupGated,
		virtualcircuittermination.SetupGated,
		virtualcircuittype.SetupGated,
		virtualdevicecontext.SetupGated,
		virtualdisk.SetupGated,
		virtualmachine.SetupGated,
		virtualmachineinterface.SetupGated,
		virtualmachineinterfaceprimarymacaddress.SetupGated,
		virtualmachinetype.SetupGated,
		vlan.SetupGated,
		vlangroup.SetupGated,
		vlantranslationpolicy.SetupGated,
		vlantranslationrule.SetupGated,
		vpntunnel.SetupGated,
		vpntunnelgroup.SetupGated,
		vpntunneltermination.SetupGated,
		vrf.SetupGated,
		webhook.SetupGated,
		wirelesslan.SetupGated,
		wirelesslangroup.SetupGated,
		wirelesslink.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		aggregate.SetupWebhookWithManager,
		asn.SetupWebhookWithManager,
		asnrange.SetupWebhookWithManager,
		availableasn.SetupWebhookWithManager,
		availableipaddress.SetupWebhookWithManager,
		availableprefix.SetupWebhookWithManager,
		availablevlan.SetupWebhookWithManager,
		cable.SetupWebhookWithManager,
		cablebundle.SetupWebhookWithManager,
		circuit.SetupWebhookWithManager,
		circuitgroup.SetupWebhookWithManager,
		circuitgroupassignment.SetupWebhookWithManager,
		circuitprovider.SetupWebhookWithManager,
		circuitprovideraccount.SetupWebhookWithManager,
		circuitprovidernetwork.SetupWebhookWithManager,
		circuittermination.SetupWebhookWithManager,
		circuittype.SetupWebhookWithManager,
		cluster.SetupWebhookWithManager,
		clustergroup.SetupWebhookWithManager,
		clustertype.SetupWebhookWithManager,
		configcontext.SetupWebhookWithManager,
		configcontextprofile.SetupWebhookWithManager,
		configtemplate.SetupWebhookWithManager,
		consoleporttemplate.SetupWebhookWithManager,
		consoleserverporttemplate.SetupWebhookWithManager,
		contact.SetupWebhookWithManager,
		contactassignment.SetupWebhookWithManager,
		contactgroup.SetupWebhookWithManager,
		contactrole.SetupWebhookWithManager,
		customfield.SetupWebhookWithManager,
		customfieldchoiceset.SetupWebhookWithManager,
		customlink.SetupWebhookWithManager,
		datasource.SetupWebhookWithManager,
		device.SetupWebhookWithManager,
		devicebay.SetupWebhookWithManager,
		devicebaytemplate.SetupWebhookWithManager,
		deviceconsoleport.SetupWebhookWithManager,
		deviceconsoleserverport.SetupWebhookWithManager,
		devicefrontport.SetupWebhookWithManager,
		deviceinterface.SetupWebhookWithManager,
		deviceinterfaceprimarymacaddress.SetupWebhookWithManager,
		devicemodulebay.SetupWebhookWithManager,
		deviceoobip.SetupWebhookWithManager,
		devicepoweroutlet.SetupWebhookWithManager,
		devicepowerport.SetupWebhookWithManager,
		devicerearport.SetupWebhookWithManager,
		devicerole.SetupWebhookWithManager,
		devicetag.SetupWebhookWithManager,
		devicetype.SetupWebhookWithManager,
		eventrule.SetupWebhookWithManager,
		exporttemplate.SetupWebhookWithManager,
		fhrpgroup.SetupWebhookWithManager,
		fhrpgroupassignment.SetupWebhookWithManager,
		frontporttemplate.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		ikepolicy.SetupWebhookWithManager,
		ikeproposal.SetupWebhookWithManager,
		interfacetemplate.SetupWebhookWithManager,
		inventoryitem.SetupWebhookWithManager,
		inventoryitemrole.SetupWebhookWithManager,
		inventoryitemtemplate.SetupWebhookWithManager,
		ipaddress.SetupWebhookWithManager,
		ipamrole.SetupWebhookWithManager,
		iprange.SetupWebhookWithManager,
		ipsecpolicy.SetupWebhookWithManager,
		ipsecprofile.SetupWebhookWithManager,
		ipsecproposal.SetupWebhookWithManager,
		l2vpn.SetupWebhookWithManager,
		l2vpntermination.SetupWebhookWithManager,
		location.SetupWebhookWithManager,
		macaddress.SetupWebhookWithManager,
		manufacturer.SetupWebhookWithManager,
		module.SetupWebhookWithManager,
		modulebaytemplate.SetupWebhookWithManager,
		moduletype.SetupWebhookWithManager,
		moduletypeprofile.SetupWebhookWithManager,
		notificationgroup.SetupWebhookWithManager,
		owner.SetupWebhookWithManager,
		ownergroup.SetupWebhookWithManager,
		permission.SetupWebhookWithManager,
		platform.SetupWebhookWithManager,
		powerfeed.SetupWebhookWithManager,
		poweroutlettemplate.SetupWebhookWithManager,
		powerpanel.SetupWebhookWithManager,
		powerporttemplate.SetupWebhookWithManager,
		prefix.SetupWebhookWithManager,
		primaryip.SetupWebhookWithManager,
		rack.SetupWebhookWithManager,
		rackgroup.SetupWebhookWithManager,
		rackreservation.SetupWebhookWithManager,
		rackrole.SetupWebhookWithManager,
		racktype.SetupWebhookWithManager,
		rearporttemplate.SetupWebhookWithManager,
		region.SetupWebhookWithManager,
		rir.SetupWebhookWithManager,
		routetarget.SetupWebhookWithManager,
		service.SetupWebhookWithManager,
		servicetemplate.SetupWebhookWithManager,
		site.SetupWebhookWithManager,
		sitegroup.SetupWebhookWithManager,
		tag.SetupWebhookWithManager,
		tenant.SetupWebhookWithManager,
		tenantgroup.SetupWebhookWithManager,
		token.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		virtualchassis.SetupWebhookWithManager,
		virtualchassismaster.SetupWebhookWithManager,
		virtualcircuit.SetupWebhookWithManager,
		virtualcircuittermination.SetupWebhookWithManager,
		virtualcircuittype.SetupWebhookWithManager,
		virtualdevicecontext.SetupWebhookWithManager,
		virtualdisk.SetupWebhookWithManager,
		virtualmachine.SetupWebhookWithManager,
		virtualmachineinterface.SetupWebhookWithManager,
		virtualmachineinterfaceprimarymacaddress.SetupWebhookWithManager,
		virtualmachinetype.SetupWebhookWithManager,
		vlan.SetupWebhookWithManager,
		vlangroup.SetupWebhookWithManager,
		vlantranslationpolicy.SetupWebhookWithManager,
		vlantranslationrule.SetupWebhookWithManager,
		vpntunnel.SetupWebhookWithManager,
		vpntunnelgroup.SetupWebhookWithManager,
		vpntunneltermination.SetupWebhookWithManager,
		vrf.SetupWebhookWithManager,
		webhook.SetupWebhookWithManager,
		wirelesslan.SetupWebhookWithManager,
		wirelesslangroup.SetupWebhookWithManager,
		wirelesslink.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
